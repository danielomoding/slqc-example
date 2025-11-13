-- name: FetchPostsByUserId :many
SELECT *
FROM posts
where user_id = $1;
-- name: CreatePost :exec
INSERT INTO posts (user_id, content)
VALUES($1, $2);
-- name: AddMetadata :exec
UPDATE posts
SET metadata = $2
WHERE id = $1;
-- name: FeaturedPostsByMetadata :many
SELECT *
FROM posts
WHERE metadata @> $1;