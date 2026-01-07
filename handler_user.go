package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"github.com/Suplano/go-web-scraper/internal/db"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Name string `json:"name"`	
	}

	var p params
	error := json.NewDecoder(r.Body).Decode(&p)
	if error != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	fmt.Println("Received request to create user:", p)
	
	user, error := apiCfg.DB.CreateUser(r.Context(), db.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      p.Name,
	})
	if error != nil {
		fmt.Println("Failed to create user:", error)
		respondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}
	respondWithJSON(w, 201, user)
}
 
func (apiCfg *apiConfig) handleGetUserByApiKey(w http.ResponseWriter, r *http.Request, user db.User) {	
	respondWithJSON(w, 200, user)
}

func (apiCfg *apiConfig) handleGetPostsForUser(w http.ResponseWriter, r *http.Request, user db.User) {	
	posts, error := apiCfg.DB.GetPostsForUser(r.Context(), db.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  10,
	})
	if error != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get posts for user")
		return 
	}
	respondWithJSON(w, 200, posts)
}