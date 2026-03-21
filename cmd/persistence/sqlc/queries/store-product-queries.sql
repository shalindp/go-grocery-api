-- name: GetStoreProducts :many
select sqlc.embed(store_product)
from store_product
where store_sku = any (@skus::varchar(255)[])
  and store_name = @store_name
  and is_deleted = false;

-- name: CreateStoreProducts :copyfrom
insert into store_product (store_name, barcode, store_sku, name, brand, image_url, unit_and_size, max_quantity)
values (@store_name, @barcode, @store_sku, @name, @brand, @image_url, @unit_and_size, @max_quantity);

-- name: UpdateStoreProducts :exec
update store_product
set barcode          = @barcode,
    name             = @name,
    brand            = @brand,
    image_url        = @image_url,
    unit_and_size    = @unit_and_size,
    max_quantity     = @max_quantity,
    last_updated_utc = now()
where store_sku = @store_sku
  and store_name = @store_name;

-- name: UpsertStoreProduct :exec
INSERT INTO store_product (store_name, barcode, store_sku, name, brand, image_url, unit_and_size, max_quantity)
VALUES (@store_name, @barcode, @store_sku, @name, @brand, @image_url, @unit_and_size, @max_quantity)
ON CONFLICT (store_name, store_sku) DO UPDATE SET
    barcode = EXCLUDED.barcode,
    name = EXCLUDED.name,
    brand = EXCLUDED.brand,
    image_url = EXCLUDED.image_url,
    unit_and_size = EXCLUDED.unit_and_size,
    max_quantity = EXCLUDED.max_quantity,
    last_updated_utc = now();

-- name: GetAllStoreProducts :many
select sqlc.embed(store_product)
from store_product
where is_deleted = false;

