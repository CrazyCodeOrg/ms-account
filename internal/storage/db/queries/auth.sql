-- name: CreateUser :one
INSERT INTO credentials (username, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, username, email, role, is_active;

-- name: GetCredentialsByLogin :one
SELECT id, username, email, password_hash, role, is_active 
FROM credentials
WHERE email=$1 OR username=$1;

-- name: CreateSession :one
INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip_address, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetSessionByHash :one
SELECT id, user_id, refresh_token_hash, expires_at FROM sessions
WHERE refresh_token_hash=$1;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE refresh_token_hash=$1;