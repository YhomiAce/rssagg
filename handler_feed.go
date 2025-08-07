package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/YhomiAce/rssagg/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type CreateFeedRequestBody struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	}

	var feedParams = CreateFeedRequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&feedParams)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error Parsing JSON: %v", err))
		return
	}

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        uuid.New(),
		Name:      feedParams.Name,
		Url:       feedParams.Url,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
	})
	respondWithJSON(w, 201, databaseFeedToFeed(feed))
}

func (apiCfg *apiConfig) handlerGetUserFeeds(w http.ResponseWriter, r *http.Request, user database.User) {
	feeds, err := apiCfg.DB.ListFeeds(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Failed to fetch  feeds: %v", err))
	}

	respondWithJSON(w, 200, databaseFeedsToFeeds(feeds))
}

func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiCfg.DB.GetFeeds(r.Context())
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Failed to fetch  feeds: %v", err))
	}

	respondWithJSON(w, 200, databaseFeedsToFeeds(feeds))
}
