-- name: ListProducts :many
SELECT * FROM Products;

-- name: FindByProductId :one
SELECT * FROM Products where id=$1;