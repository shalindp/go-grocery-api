-- name: CreateProduct :one
insert into product (barcode, brand, name, image_url, unit_and_size, max_quantity)
values ($1, $2, $3, $4, $5, $6)
returning *;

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
