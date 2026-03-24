-- name: CreateAppUser :one
insert into app_user (username, password_hash)
values ($1, $2)
returning *;

-- name: GetAppUserByID :one
select * from app_user
where app_user_id = $1 and is_deleted = false;

-- name: GetAppUserByUsername :one
select * from app_user
where username = $1 and is_deleted = false;

-- name: ListAppUsers :many
select * from app_user
where is_deleted = false
order by created_utc desc;

-- name: UpdateAppUser :one
update app_user
set username = $2, password_hash = $3, last_updated_utc = now()
where app_user_id = $1 and is_deleted = false
returning *;

-- name: DeleteAppUser :exec
update app_user
set is_deleted = true, last_updated_utc = now()
where app_user_id = $1;
-- name: UpsertPaknsaveSession :one
insert into paknsave_session (access_token, expires_utc)
values ($1, $2)
on conflict do update set
  access_token = excluded.access_token,
  expires_utc = excluded.expires_utc
returning *;

-- name: GetPaknsaveSession :one
select * from paknsave_session;

-- name: GetValidPaknsaveSession :one
select * from paknsave_session
where expires_utc > now();

-- name: DeletePaknsaveSession :exec
delete from paknsave_session;
-- name: CreateProduct :one
insert into product (barcode, brand, name, image_url, unit_and_size, max_quantity)
values ($1, $2, $3, $4, $5, $6)
returning *;

-- name: CreateProductWithJunction :many
WITH new_product AS (
    INSERT INTO product (barcode, brand, name, image_url, unit_and_size, max_quantity)
    VALUES (@barcode, @brand, @name, @image_url, @unit_and_size, @max_quantity)
    RETURNING product_id, barcode
)
INSERT INTO product_store_product (product_id, store_product_id)
SELECT np.product_id, sp.store_product_id
FROM new_product np
JOIN store_product sp ON sp.barcode = np.barcode AND sp.is_deleted = false
RETURNING product_id, store_product_id;

-- name: GetProductByID :one
select * from product
where product_id = $1 and is_deleted = false;

-- name: GetProductByBarcode :one
select * from product
where barcode = $1 and is_deleted = false;

-- name: ListProducts :many
select * from product
where is_deleted = false
order by created_utc desc;

-- name: ListProductsByBarcode :many
select * from product
where barcode = $1 and is_deleted = false;

-- name: UpdateProduct :one
update product
set barcode = $2, brand = $3, name = $4, image_url = $5, unit_and_size = $6, max_quantity = $7, last_updated_utc = now()
where product_id = $1 and is_deleted = false
returning *;

-- name: DeleteProduct :exec
update product
set is_deleted = true, last_updated_utc = now()
where product_id = $1;

-- name: DeleteAllProducts :exec
DELETE FROM product;

-- name: GetAllProducts :many
select p.product_id,
       p.barcode,
       p.image_url,
       p.brand,
       p.name,
       p.unit_and_size,
       p.max_quantity,
       sp.store_sku,
       sp.store_name
from product p
         join product_store_product psp on p.product_id = psp.product_id
         join store_product sp on psp.store_product_id = sp.store_product_id
where p.is_deleted = false
order by p.product_id asc;
-- name: CreateProductStoreProduct :one
insert into product_store_product (product_id, store_product_id)
values ($1, $2)
returning *;

-- name: GetStoreProductsByProductID :many
select sp.* from store_product sp
join product_store_product psp on sp.store_product_id = psp.store_product_id
where psp.product_id = $1 and sp.is_deleted = false;

-- name: GetProductByStoreProductID :one
select p.* from product p
join product_store_product psp on p.product_id = psp.product_id
where psp.store_product_id = $1 and p.is_deleted = false;

-- name: DeleteProductStoreProduct :exec
delete from product_store_product
where product_id = $1 and store_product_id = $2;

-- name: DeleteProductStoreProductsByProductID :exec
delete from product_store_product
where product_id = $1;

-- name: DeleteProductStoreProductsByStoreProductID :exec
delete from product_store_product
where store_product_id = $1;

-- name: DeleteAllProductStoreProducts :exec
DELETE FROM product_store_product;
-- name: CreateRefreshToken :one
insert into refresh_token (app_user_id, token, expires_utc)
values ($1, $2, $3)
returning *;

-- name: GetRefreshToken :one
select * from refresh_token
where token = $1 and is_deleted = false;

-- name: GetRefreshTokensByUserID :many
select * from refresh_token
where app_user_id = $1 and is_deleted = false;

-- name: DeleteRefreshToken :exec
update refresh_token
set is_deleted = true, last_updated_utc = now()
where token = $1;

-- name: DeleteRefreshTokensByUserID :exec
update refresh_token
set is_deleted = true, last_updated_utc = now()
where app_user_id = $1;
-- name: CreateSelectedStore :one
insert into selected_stores (app_user_id, store_name, store_id, is_active)
values ($1, $2, $3, $4)
returning *;

-- name: GetSelectedStoresByUserID :many
select * from selected_stores
where app_user_id = $1;

-- name: GetSelectedStoreByUserAndStoreName :one
select * from selected_stores
where app_user_id = $1 and store_name = $2;

-- name: UpdateSelectedStore :one
update selected_stores
set store_id = $3, is_active = $4
where app_user_id = $1 and store_name = $2
returning *;

-- name: DeleteSelectedStore :exec
delete from selected_stores
where app_user_id = $1 and store_name = $2;

-- name: DeleteAllSelectedStoresByUserID :exec
delete from selected_stores
where app_user_id = $1;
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

-- name: UpsertWoolworthsSession :one
insert into woolworths_session (store_id, cookies, expires_utc)
values ($1, $2, $3)
on conflict (store_id) do update set
  cookies = excluded.cookies,
  expires_utc = excluded.expires_utc
returning *;

-- name: GetWoolworthsSession :one
select * from woolworths_session
where store_id = $1;

-- name: GetValidWoolworthsSession :one
select * from woolworths_session
where expires_utc > now();

-- name: DeleteWoolworthsSession :exec
delete from woolworths_session
where store_id = $1;
