drop table if exists product;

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
