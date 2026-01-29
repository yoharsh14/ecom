-- name: ListProducts :many
SELECT * FROM Products;

-- name: FindByProductId :one
SELECT * FROM Products where id=$1;

-- name: FindByLimitOffset :many
SELECT * FROM Products ORDER BY id LIMIT $1 OFFSET $2;

-- name: FindByOrderId :one
SELECT * FROM ORDERS where id=$1;

-- name: ListOrders :many
SELECT * FROM ORDERS;

-- name: CreateOrderItem :one
INSERT INTO ORDER_ITEMS (order_id,product_id,quantity,price_cents)
VALUES ($1,$2,$3,$4) RETURNING *;

-- name: CreateOrder :one
INSERT INTO ORDERS (CUSTOMER_ID)
VALUES ($1) RETURNING *;

-- name: CreateProduct :one
INSERT INTO PRODUCTS (name,price_in_centers,quantity,created_at)
VALUES ($1,$2,$3,$4) RETURNING *;