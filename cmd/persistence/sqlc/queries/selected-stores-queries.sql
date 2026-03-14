-- name: CreateSelectedStore :one
insert into selected_stores (app_user_id, store_name, store_id, is_active)
values ($1, $2, $3, $4)
returning *;

-- name: GetSelectedStoresByUserID :many
select * from selected_stores
where app_user_id = $1;

-- name: GetSelectedStoreByUserAndStoreName :one
select * from selected_stores
where app_user_id = $1 and store_name = $2;

-- name: UpdateSelectedStore :one
update selected_stores
set store_id = $3, is_active = $4
where app_user_id = $1 and store_name = $2
returning *;

-- name: DeleteSelectedStore :exec
delete from selected_stores
where app_user_id = $1 and store_name = $2;

-- name: DeleteAllSelectedStoresByUserID :exec
delete from selected_stores
where app_user_id = $1;
