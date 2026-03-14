-- name: UpsertPaknsaveSession :one
insert into paknsave_session (access_token, expires_utc)
values ($1, $2)
on conflict do update set
  access_token = excluded.access_token,
  expires_utc = excluded.expires_utc
returning *;

-- name: GetPaknsaveSession :one
select * from paknsave_session;

-- name: GetValidPaknsaveSession :one
select * from paknsave_session
where expires_utc > now();

-- name: DeletePaknsaveSession :exec
delete from paknsave_session;
