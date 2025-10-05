-- name: CreateUser :one
INSERT INTO users (email, password, name, role)
VALUES (
  sqlc.arg('email'),
  sqlc.arg('password'),
  sqlc.arg('name'),
  COALESCE(NULLIF(sqlc.arg('role'), ''), 'user')
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = sqlc.arg('id')::uuid;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = sqlc.arg('email');

-- name: ListUsersAll :many
SELECT * FROM users
ORDER BY created_at DESC, id DESC
LIMIT  sqlc.arg('limit')::int
OFFSET sqlc.arg('offset')::int;


-- name: ListUsersFiltered :many
SELECT * FROM users
WHERE (sqlc.narg('role') IS NULL OR role = sqlc.narg('role'))
  AND (sqlc.narg('is_active') IS NULL OR is_active = sqlc.narg('is_active')::bool)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit')::int OFFSET sqlc.arg('offset')::int;

-- name: UpdateUser :one
UPDATE users SET
  email      = COALESCE(NULLIF(sqlc.arg('email'), ''), email),
  name       = COALESCE(NULLIF(sqlc.arg('name'), ''), name),
  role       = COALESCE(NULLIF(sqlc.arg('role'), ''), role),
  is_active  = COALESCE(sqlc.narg('is_active')::bool, is_active),
  updated_at = now()
WHERE id = sqlc.arg('id')::uuid
RETURNING *;

-- name: DeleteUser :one
DELETE FROM users WHERE id = sqlc.arg('id')::uuid
RETURNING *;
