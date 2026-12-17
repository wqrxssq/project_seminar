-- name: ListStories :many
SELECT id, title, body
FROM stories
ORDER BY position;

-- name: GetStory :one
SELECT id, title, body
FROM stories
WHERE id = $1;
