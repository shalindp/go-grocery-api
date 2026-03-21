-- Extensions
create extension if not exists "uuid-ossp";
create table app_user
(
    app_user_id      uuid primary key      default uuid_generate_v4(),
    username         varchar(255) not null unique,
    password_hash    varchar(255) not null,

    is_deleted       boolean      not null default false,
    created_utc      timestamptz  not null default now(),
    last_updated_utc timestamptz  not null default now()
);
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
create table selected_stores
(
    app_user_id uuid         not null,
    store_name  varchar(200) not null,
    store_id    varchar(255) not null,
    is_active   boolean      not null default true,

    constraint fk_userId foreign key (app_user_id)
        references app_user (app_user_id)
        on delete cascade,

    constraint storeNameCheck check (store_name in ('responses', 'paknsave', 'newworld'))
);
create table product
(
    product_id       uuid primary key      default uuid_generate_v4(),

    barcode          varchar(255) not null,
    brand            varchar(255) not null,
    name             varchar(255) not null,

    image_url        varchar(512) not null default '',
    unit_and_size    varchar(255),
    max_quantity     float,

    is_deleted       boolean      not null default false,
    created_utc      timestamptz  not null default now(),
    last_updated_utc timestamptz  not null default now()
);
create table store_product
(
    store_product_id uuid primary key      default uuid_generate_v4(),
    store_name       varchar(200) not null,

    barcode          varchar(255) not null,
    store_sku        varchar(255) not null,

    name             varchar(255) not null,
    brand            varchar(255),

    image_url        varchar(512) not null default '',

    unit_and_size    varchar(255),
    max_quantity     float,

    is_deleted       boolean      not null default false,
    created_utc      timestamptz  not null default now(),
    last_updated_utc timestamptz  not null default now(),

    constraint storeNameCheck check (store_name in ('Woolworths', 'PaknSave', 'NewWorld')),
    constraint store_product_unique unique (store_name, store_sku)
);
create table product_store_product
(
    product_id       uuid not null,
    store_product_id uuid not null,

    constraint fk_productId foreign key (product_id)
        references product (product_id)
        on delete cascade,
    constraint fk_store_productId foreign key (store_product_id)
        references store_product (store_product_id)
        on delete cascade
);
create table woolworths_session
(
    store_id    varchar(255) not null,
    cookies     TEXT         not null,
    expires_utc timestamptz  not null
);
create table paknsave_session
(
    access_token TEXT        not null,
    expires_utc  timestamptz not null
);
