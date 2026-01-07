package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Suplano/go-web-scraper/internal/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handleCreateFeedFollows(w http.ResponseWriter, r *http.Request, user db.User) {
	type params struct {
		FeedID uuid.UUID `json:"feed_id"`
	}

	var p params
	error := json.NewDecoder(r.Body).Decode(&p)
	if error != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	fmt.Println("Received request to create feed:", p)

	feed, error := apiCfg.DB.CreateFeedFollow(r.Context(), db.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    p.FeedID,
		UserID:    user.ID,
	})
	if error != nil {
		fmt.Println("Failed to create feed follow:", error)
		respondWithError(w, http.StatusInternalServerError, "Failed to create feed follow")
		return
	}
	respondWithJSON(w, 201, feed)
}

func (apiCfg *apiConfig) getFeedFollows(w http.ResponseWriter, r *http.Request, user db.User) {
	feeds, error := apiCfg.DB.GetFeedFollow(r.Context(), user.ID)
	if error != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get feed follows")
		return
	}
	respondWithJSON(w, 200, feeds)
}

func (apiCfg *apiConfig) deleteFeedFollow(w http.ResponseWriter, r *http.Request, user db.User) {
	feedFollowIDStr := chi.URLParam(r, "feed_id")
	feedFollowID, err := uuid.Parse(feedFollowIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid feed follow ID")
		return
	}

	err = apiCfg.DB.DeleteFeedFollow(r.Context(), db.DeleteFeedFollowParams{
		ID:     feedFollowID,
		UserID: user.ID,
	})
	if err != nil {
		fmt.Println("Failed to delete feed follow:", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete feed follow")
		return
	}
	respondWithJSON(w, 200, struct{}{})
}
	

 
