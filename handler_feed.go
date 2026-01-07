package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Suplano/go-web-scraper/internal/db"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handleCreateFeed(w http.ResponseWriter, r *http.Request, user db.User) {
	type params struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	}

	var p params
	error := json.NewDecoder(r.Body).Decode(&p)
	if error != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	fmt.Println("Received request to create feed:", p)

	feed, error := apiCfg.DB.CreateFeed(r.Context(), db.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      p.Name,
		Url:       p.Url,
		UserID:    user.ID,
	})
	if error != nil {
		fmt.Println("Failed to create feed:", error)
		respondWithError(w, http.StatusInternalServerError, "Failed to create feed")
		return
	}
	respondWithJSON(w, 201, feed)
}

func (apiCfg *apiConfig) getFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, error := apiCfg.DB.GetFeeds(r.Context())
	if error != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get feeds")
		return
	}
	respondWithJSON(w, 200, feeds)
}
 
