-- name: CreateBook :one
INSERT INTO books (title, author)
VALUES ($1, $2)
RETURNING *;


-- name: GetBook :one
SELECT * FROM books WHERE id = $1;


-- name: ListBooks :many
SELECT * FROM books
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: UpdateBook :one
UPDATE books
SET title = $2, author = $3, updated_at = now()
WHERE id = $1
RETURNING *;


-- name: DeleteBook :one
DELETE FROM books WHERE id = $1 RETURNING id;