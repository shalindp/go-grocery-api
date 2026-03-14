-- name: CreateAppUser :one
insert into app_user (username, password_hash)
values ($1, $2)
returning *;

-- name: GetAppUserByID :one
select * from app_user
where app_user_id = $1 and is_deleted = false;

-- name: GetAppUserByUsername :one
select * from app_user
where username = $1 and is_deleted = false;

-- name: ListAppUsers :many
select * from app_user
where is_deleted = false
order by created_utc desc;

-- name: UpdateAppUser :one
update app_user
set username = $2, password_hash = $3, last_updated_utc = now()
where app_user_id = $1 and is_deleted = false
returning *;

-- name: DeleteAppUser :exec
update app_user
set is_deleted = true, last_updated_utc = now()
where app_user_id = $1;
