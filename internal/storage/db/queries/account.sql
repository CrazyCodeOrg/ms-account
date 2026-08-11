-- name: CreateProfile :exec
INSERT INTO profiles (account_id)
VALUES ($1);