-- name: ListProducts :many
SELECT * FROM products;

-- name: FindProductById :one
SELECT * from products
where id = $1; 

-- name: CreateOrder :one
INSERT INTO orders (
    customer_id
) VALUES ($1) RETURNING *;


-- name: CreateOrderItems :one
INSERT INTO  order_items (order_id, product_id, quantity, price_in_cents )  
VALUES($1, $2, $3, $4 )
RETURNING *;
;

