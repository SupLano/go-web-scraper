-- name: CreatePost :one
INSERT INTO posts (
    id,
    created_at,
    updated_at,
    title,
    link,
    description,
    pub_date,
    feed_id,
    user_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;


-- name: GetPostByID :one
SELECT * FROM posts WHERE id = $1 AND user_id = $2;

-- name: GetPostsForUser :many
SELECT posts.* FROM posts JOIN feeds_follows 
ON posts.feed_id = feeds_follows.feed_id 
WHERE feeds_follows.user_id = $1
ORDER BY posts.created_at DESC LIMIT $2;


