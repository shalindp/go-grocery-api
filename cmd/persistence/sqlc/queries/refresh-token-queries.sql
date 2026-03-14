-- name: CreateRefreshToken :one
insert into refresh_token (app_user_id, token, expires_utc)
values ($1, $2, $3)
returning *;

-- name: GetRefreshToken :one
select * from refresh_token
where token = $1 and is_deleted = false;

-- name: GetRefreshTokensByUserID :many
select * from refresh_token
where app_user_id = $1 and is_deleted = false;

-- name: DeleteRefreshToken :exec
update refresh_token
set is_deleted = true, last_updated_utc = now()
where token = $1;

-- name: DeleteRefreshTokensByUserID :exec
update refresh_token
set is_deleted = true, last_updated_utc = now()
where app_user_id = $1;
