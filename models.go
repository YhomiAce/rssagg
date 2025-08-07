package main

import (
	"time"

	"github.com/YhomiAce/rssagg/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	ApiKey    string    `json:"apiKey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Feed struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Url       string    `json:"url"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FeedFollows struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	FeedID    uuid.UUID `json:"feed_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func databaseUserToUser(dbUser database.User) User {
	return User{
		ID:        dbUser.ID,
		Name:      dbUser.Name,
		ApiKey:    dbUser.ApiKey,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
	}
}

func databaseFeedToFeed(dbFeed database.Feed) Feed {
	return Feed{
		ID:        dbFeed.ID,
		Name:      dbFeed.Name,
		Url:       dbFeed.Url,
		UserID:    dbFeed.UserID,
		CreatedAt: dbFeed.CreatedAt,
		UpdatedAt: dbFeed.UpdatedAt,
	}
}

func databaseUsersToUsers(dbUsers []database.User) []User {
	users := []User{}
	for _, user := range dbUsers {
		users = append(users, databaseUserToUser(user))
	}
	return users
}

func databaseFeedsToFeeds(dbFeeds []database.Feed) []Feed {
	feeds := []Feed{}
	for _, feed := range dbFeeds {
		feeds = append(feeds, databaseFeedToFeed(feed))
	}
	return feeds
}

func databaseFeedFollowToFeedFollow(dbFeed database.FeedsFollow) FeedFollows {
	return FeedFollows{
		ID:        dbFeed.ID,
		UserID:    dbFeed.UserID,
		FeedID:    dbFeed.FeedID,
		CreatedAt: dbFeed.CreatedAt,
		UpdatedAt: dbFeed.UpdatedAt,
	}
}

func databaseFeedFollowsToFeedFollows(dbFeeds []database.FeedsFollow) []FeedFollows {
	follows := []FeedFollows{}
	for _, feed := range dbFeeds {
		follows = append(follows, databaseFeedFollowToFeedFollow(feed))
	}
	return follows
}

type Post struct {
	ID          uuid.UUID	`json:"id"`
	Title       string		`json:"title"`
	Description *string 		`json:"description"`
	PublishedAt time.Time 		`json:"published_at"`
	Url         string 			`json:"url"`
	FeedID      uuid.UUID		`json:"feed_id"`
	CreatedAt   time.Time 		`json:"created_at"`
	UpdatedAt   time.Time 		`json:"updated_at"`
}

func databasePostToPost(dbPost database.Post) Post {
	var description *string
	if dbPost.Description.Valid {
		description = &dbPost.Description.String
	}
	return Post{
		ID:        dbPost.ID,
		Title:    dbPost.Title,
		Url:    dbPost.Url,
		PublishedAt:    dbPost.PublishedAt,
		FeedID:    dbPost.FeedID,
		CreatedAt: dbPost.CreatedAt,
		UpdatedAt: dbPost.UpdatedAt,
		Description: description,
	}
}

func databasePostsToPosts(dbPost []database.Post) []Post {
	posts := []Post{}
	for _, post := range dbPost {
		posts = append(posts, databasePostToPost(post))
	}
	return posts
}