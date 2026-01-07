package main

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"github.com/Suplano/go-web-scraper/internal/db"
	"github.com/google/uuid"
)



func StartScraping(db *db.Queries, concurrency int, timeBetweenRequest time.Duration) {
	log.Printf("Scraping started, Scraping on %d", concurrency)
	ticker := time.NewTicker(timeBetweenRequest)
	
	for {
		select {
			case <-ticker.C:
				feeds, error := db.GetNextFeedsToFetch(context.Background(), int32(concurrency))
				if error != nil {
					log.Println("Failed to get next feeds to fetch:", error)
					continue
				}
				wg := &sync.WaitGroup{}
				wg.Add(len(feeds))
				for _, feed := range feeds {
					go scrapeFeed(feed, db, wg)
				}
				wg.Wait()
			case <-context.Background().Done():
				log.Println("Scraping stopped")
				return
		}
	}
}

func scrapeFeed(feed db.Feed, queries *db.Queries, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Printf("Scraping feed: %s", feed.Name)
	 error := queries.MarkFeedFetched(context.Background(),db.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		ID: feed.ID,
		UserID: feed.UserID,
	})
	if error != nil {
		log.Println("Failed to mark feed fetched:", error)
		return
	}

	RSSFeed, error := 	UrlToFeed(feed.Url)
	if error != nil {
		log.Println("Failed to get RSS feed:", error)
		return
	}
	for _, item := range RSSFeed.Channel.Items {
		description := sql.NullString{}
		if item.Description != "" {
			description = sql.NullString{String: item.Description, Valid: true}
		}
		pubDate, error := time.Parse(time.RFC1123, item.PubDate)
		if error != nil {
			log.Println("Failed to parse pub date:", error)
			continue
		}
		post, error := queries.CreatePost(context.Background(),db.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title: item.Title,
			Link: item.Link,
			Description: description,
			PubDate: sql.NullTime{Time: pubDate, Valid: true},
			FeedID: feed.ID,
			UserID: feed.UserID,
		})
		
		if error != nil {
			log.Println("Failed to create post:", error)
			continue
		}
		log.Println("Blog post created - ", post.Title)
	}
	
}

	
	
