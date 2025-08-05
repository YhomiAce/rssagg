-- name: CreateFeed :one

INSERT INTO feeds(id, name, url, created_at, updated_at, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListFeeds :many

SELECT * from feeds WHERE user_id = $1;

-- name: GetFeeds :many

SELECT * FROM feeds;