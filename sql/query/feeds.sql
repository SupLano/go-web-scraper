-- name: CreateFeed :one
INSERT INTO feeds (
    id,
    created_at,
    updated_at,
    name,
    url,
    user_id
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;


-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: GetNextFeedsToFetch :many
SELECT * FROM feeds WHERE last_fetched_at IS NULL OR last_fetched_at < (CURRENT_DATE - INTERVAL '1 day') LIMIT $1;

-- name: UpdateFeedLastFetchedAt :exec
UPDATE feeds SET last_fetched_at = $1 WHERE id = $2 AND user_id = $3;

-- name: MarkFeedFetched :exec
UPDATE feeds SET last_fetched_at = $1 WHERE id = $2 AND user_id = $3;