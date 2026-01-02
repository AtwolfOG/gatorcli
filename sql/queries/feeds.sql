-- name: AddFeed :one
INSERT INTO feeds(id, name, url, user_id, created_at, updated_at) VALUES($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name AS feed_name, feeds.url AS feed_url, users.name AS user_name 
FROM feeds 
INNER JOIN users 
ON feeds.user_id = users.id
ORDER BY feeds.created_at;

-- name: GetFeedByUrl :one 
SELECT * 
FROM feeds
WHERE url = $1;

-- name: MarkFetchedFeed :exec
UPDATE feeds
SET updated_at = $2, last_fetched_at = $2
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds
ORDER BY updated_at NULLS FIRST
LIMIT 1;
