drop table if exists app_user;

create table app_user
(
    app_user_id      uuid primary key      default uuid_generate_v4(),
    username         varchar(255) not null unique,
    password_hash    varchar(255) not null,

    is_deleted       boolean      not null default false,
    created_utc      timestamptz  not null default now(),
    last_updated_utc timestamptz  not null default now()
);
