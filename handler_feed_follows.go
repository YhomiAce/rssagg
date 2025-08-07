package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/YhomiAce/rssagg/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type FollowFeedRequestBody struct {
		FeedID uuid.UUID `json:"feedId"`
	}

	var feedParams = FollowFeedRequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&feedParams)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error Parsing JSON: %v", err))
		return
	}

	feed, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feedParams.FeedID,
	})
	respondWithJSON(w, 201, databaseFeedFollowToFeedFollow(feed))
}

func (apiCfg *apiConfig) handlerUserFollowedFeeds(w http.ResponseWriter, r *http.Request, user database.User) {
	feeds, err := apiCfg.DB.ListFollowedFeeds(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Failed to fetch  feeds: %v", err))
	}

	respondWithJSON(w, 200, databaseFeedFollowsToFeedFollows(feeds))
}

func (apiCfg *apiConfig) handlerDeleteFollowedFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowId := chi.URLParam(r, "feed_follow_id")
	followId, err := uuid.Parse(feedFollowId)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("couldn't parse follow ID %v", err))
		return
	}

	err = apiCfg.DB.DeleteFollowFeed(r.Context(), database.DeleteFollowFeedParams{ID: followId, UserID: user.ID})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't Delete Followed Feed %v", err))
	}

	respondWithJSON(w, 200, struct{}{})
}
