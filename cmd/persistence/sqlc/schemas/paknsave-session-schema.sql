drop table if exists paknsave_session;

create table paknsave_session
(
    access_token TEXT        not null,
    expires_utc  timestamptz not null
);
