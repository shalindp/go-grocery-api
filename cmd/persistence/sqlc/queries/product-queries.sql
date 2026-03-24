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
