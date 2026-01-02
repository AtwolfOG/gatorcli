-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS ( 
    INSERT INTO feed_follows(id, user_id, feed_id, created_at, updated_at)
    VALUES($1, $2, $3, $4, $5)
    RETURNING *
) SELECT
inserted_feed_follow.*, feeds.name AS feed_name, users.name AS user_name FROM inserted_feed_follow 
INNER JOIN users
ON users.id = inserted_feed_follow.user_id
INNER JOIN feeds
ON inserted_feed_follow.feed_id = feeds.id;

-- name: GetFeedFollowForUser :many
SELECT feed_follows.*, feeds.name AS feed_name, users.name AS user_name
FROM feed_follows
INNER JOIN users
ON feed_follows.user_id = users.id
INNER JOIN feeds
ON feed_follows.feed_id = feeds.id
WHERE users.name = $1;

-- name: UnfollowFeedForUser :exec
DELETE FROM feed_follows 
WHERE feed_follows.feed_id IN (
    SELECT id FROM feeds WHERE feeds.url = $1
)
AND feed_follows.user_id IN (
    SELECT id FROM users WHERE users.name = $2
);