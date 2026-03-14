drop table if exists refresh_token;

create table refresh_token
(
    app_user_id      uuid         not null,
    token            varchar(255) not null,
    expires_utc      timestamptz  not null,

    is_deleted       boolean      not null default false,
    created_utc      timestamptz  not null default now(),
    last_updated_utc timestamptz  not null default now(),

    constraint fk_userId foreign key (app_user_id)
        references app_user (app_user_id)
        on delete cascade
);
