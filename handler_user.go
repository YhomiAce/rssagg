package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/YhomiAce/rssagg/internal/database"
	"github.com/google/uuid"
)

func (apCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}

	decoder := json.NewDecoder(r.Body)

	params := parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error Parsing JSON: %v", err))
		return
	}
	newUser, err := apCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      params.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't create user: %v", err))
		return
	}
	respondWithJSON(w, 200, databaseUserToUser(newUser))
}

func (apiCfg *apiConfig) handlerGetUserByApiKey(w http.ResponseWriter, r *http.Request, user database.User) {
	respondWithJSON(w, 200, databaseUserToUser(user))
}

func (apiCfg *apiConfig) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := apiCfg.DB.ListAllUsers(r.Context())
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Failed to Fetch Users: %v", err))
		return
	}
	respondWithJSON(w, 200, databaseUsersToUsers(users))
}


func (apiCfg *apiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := apiCfg.DB.GetPostsForUser(r.Context(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: 20,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Failed to fetch posts %v\n", err))
	}
	respondWithJSON(w, 200, databasePostsToPosts(posts))
}