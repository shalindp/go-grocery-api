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
