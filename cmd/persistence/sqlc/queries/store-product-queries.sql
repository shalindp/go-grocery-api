-- name: CreateStoreProduct :one
insert into store_product (store_name, barcode, store_sku, name, brand, image_url, unit_and_size, max_quantity)
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning *;

-- name: GetStoreProductByID :one
select * from store_product
where store_product_id = $1 and is_deleted = false;

-- name: GetStoreProductByBarcodeAndStore :one
select * from store_product
where barcode = $1 and store_name = $2 and is_deleted = false;

-- name: GetStoreProductBySKUAndStore :one
select * from store_product
where store_sku = $1 and store_name = $2 and is_deleted = false;

-- name: ListStoreProductsByStore :many
select * from store_product
where store_name = $1 and is_deleted = false
order by created_utc desc;

-- name: ListStoreProducts :many
select * from store_product
where is_deleted = false
order by created_utc desc;

-- name: UpdateStoreProduct :one
update store_product
set store_name = $2, barcode = $3, store_sku = $4, name = $5, brand = $6, image_url = $7, unit_and_size = $8, max_quantity = $9, last_updated_utc = now()
where store_product_id = $1 and is_deleted = false
returning *;

-- name: DeleteStoreProduct :exec
update store_product
set is_deleted = true, last_updated_utc = now()
where store_product_id = $1;

-- name: BulkUpsertStoreProducts :exec
insert into store_product (store_name, barcode, store_sku, name, brand, image_url, unit_and_size, max_quantity)
values (@store_name, @barcode, @store_sku, @name, @brand, @image_url, @unit_and_size, @max_quantity)
on conflict (barcode, store_name) do update set
  store_sku = excluded.store_sku,
  name = excluded.name,
  brand = excluded.brand,
  image_url = excluded.image_url,
  unit_and_size = excluded.unit_and_size,
  max_quantity = excluded.max_quantity,
  last_updated_utc = now();
