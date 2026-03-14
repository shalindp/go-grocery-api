drop table if exists product_store_product;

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
