drop table if exists woolworths_session;

create table woolworths_session
(
    store_id    varchar(255) not null,
    cookies     TEXT         not null,
    expires_utc timestamptz  not null
);
