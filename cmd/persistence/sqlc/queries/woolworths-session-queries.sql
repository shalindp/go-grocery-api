-- name: UpsertWoolworthsSession :one
insert into woolworths_session (store_id, cookies, expires_utc)
values ($1, $2, $3)
on conflict (store_id) do update set
  cookies = excluded.cookies,
  expires_utc = excluded.expires_utc
returning *;

-- name: GetWoolworthsSession :one
select * from woolworths_session
where store_id = $1;

-- name: GetValidWoolworthsSession :one
select * from woolworths_session
where expires_utc > now();

-- name: DeleteWoolworthsSession :exec
delete from woolworths_session
where store_id = $1;
