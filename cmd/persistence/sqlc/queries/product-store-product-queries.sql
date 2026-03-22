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
