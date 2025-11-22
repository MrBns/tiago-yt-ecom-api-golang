SELECT 
	orders.id,
	orders.customer_id,
	orders.created_at,
	order_items.product_id,
	order_items.quantity,
	order_items.id as order_id,
	products."name",
FROM orders
JOIN order_items on orders.id = order_items.id
JOIN products on order_items.product_id = products.id;