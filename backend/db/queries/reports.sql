-- name: PeriodTotals :one
-- Cancelled orders are not sales: their payments and refunds are excluded so
-- the money totals agree with the order counts (which already skip cancelled
-- orders). Without this, a paid-then-cancelled order inflates gross/net sales.
SELECT COALESCE(SUM(p.amount) FILTER (WHERE p.kind='payment' AND p.status='succeeded'),0)::numeric(14,2)::text AS gross,
       COALESCE(SUM(p.amount) FILTER (WHERE p.kind='refund'  AND p.status='succeeded'),0)::numeric(14,2)::text AS refunds,
       COUNT(*) FILTER (WHERE p.kind='refund' AND p.status='succeeded')::int AS refund_count
FROM payments p JOIN orders o ON o.id = p.order_id
WHERE p.created_at >= $1 AND p.created_at < $2 AND o.status <> 'cancelled';

-- name: PeriodOrderCount :one
SELECT COUNT(*)::int AS order_count
FROM orders
WHERE created_at >= $1 AND created_at < $2 AND status <> 'cancelled';

-- name: SalesTrend :many
WITH days AS (
    SELECT generate_series(
        date_trunc('day', now() AT TIME ZONE $1::text) - ($2::int - 1) * interval '1 day',
        date_trunc('day', now() AT TIME ZONE $1::text),
        interval '1 day')::date AS d)
SELECT to_char(d.d, 'YYYY-MM-DD') AS day,
       (SELECT (COALESCE(SUM(p.amount) FILTER (WHERE p.kind='payment' AND p.status='succeeded'),0)
              - COALESCE(SUM(p.amount) FILTER (WHERE p.kind='refund' AND p.status='succeeded'),0))
            ::numeric(14,2) FROM payments p JOIN orders o ON o.id = p.order_id
        WHERE (p.created_at AT TIME ZONE $1::text)::date = d.d AND o.status <> 'cancelled')::text AS net_sales,
       (SELECT COUNT(*) FROM orders
         WHERE (created_at AT TIME ZONE $1::text)::date = d.d AND status <> 'cancelled')::int AS order_count
FROM days d
ORDER BY d.d;

-- name: TopItems :many
SELECT oi.product_name,
       SUM(oi.quantity)::int AS quantity,
       COALESCE(SUM(oi.line_total),0)::numeric(14,2)::text AS revenue
FROM order_items oi JOIN orders o ON o.id = oi.order_id
WHERE o.created_at >= $1 AND o.created_at < $2 AND o.status <> 'cancelled'
GROUP BY oi.product_name
ORDER BY quantity DESC, revenue DESC
LIMIT $3;

-- name: HourlyOrderCounts :many
SELECT EXTRACT(hour FROM created_at AT TIME ZONE $3::text)::int AS hour, COUNT(*)::int AS order_count
FROM orders
WHERE created_at >= $1 AND created_at < $2 AND status <> 'cancelled'
GROUP BY 1 ORDER BY 1;

-- name: PaymentMethodTotals :many
SELECT p.method, COUNT(*)::int AS count, COALESCE(SUM(p.amount),0)::numeric(14,2)::text AS amount
FROM payments p JOIN orders o ON o.id = p.order_id
WHERE p.kind='payment' AND p.status='succeeded' AND p.created_at >= $1 AND p.created_at < $2
  AND o.status <> 'cancelled'
GROUP BY p.method ORDER BY p.method;

-- name: RefundTotals :one
SELECT COUNT(*)::int AS count, COALESCE(SUM(p.amount),0)::numeric(14,2)::text AS total
FROM payments p JOIN orders o ON o.id = p.order_id
WHERE p.kind='refund' AND p.status='succeeded' AND p.created_at >= $1 AND p.created_at < $2
  AND o.status <> 'cancelled';

-- name: RecentRefunds :many
SELECT o.order_number, p.amount::numeric(14,2)::text AS amount, p.created_at
FROM payments p JOIN orders o ON o.id = p.order_id
WHERE p.kind='refund' AND p.status='succeeded' AND o.status <> 'cancelled'
ORDER BY p.created_at DESC LIMIT $1;

-- name: PeriodDiscounts :one
SELECT COALESCE(SUM(discount_amount), 0)::numeric(14,2)::text AS discounts
FROM orders
WHERE created_at >= $1 AND created_at < $2 AND status <> 'cancelled';

-- name: SalesTrendRange :many
WITH days AS (
    SELECT generate_series(
        date_trunc('day', $1::timestamptz AT TIME ZONE $3::text),
        date_trunc('day', ($2::timestamptz - interval '1 second') AT TIME ZONE $3::text),
        interval '1 day')::date AS d)
SELECT to_char(d.d, 'YYYY-MM-DD') AS day,
       (SELECT (COALESCE(SUM(p.amount) FILTER (WHERE p.kind='payment' AND p.status='succeeded'),0)
              - COALESCE(SUM(p.amount) FILTER (WHERE p.kind='refund' AND p.status='succeeded'),0))
            ::numeric(14,2)::text
        FROM payments p JOIN orders o ON o.id = p.order_id
        WHERE (p.created_at AT TIME ZONE $3::text)::date = d.d
          AND p.created_at >= $1 AND p.created_at < $2
          AND o.status <> 'cancelled') AS net_sales,
       (SELECT COUNT(*) FROM orders
         WHERE (created_at AT TIME ZONE $3::text)::date = d.d
           AND created_at >= $1 AND created_at < $2 AND status <> 'cancelled')::int AS order_count
FROM days d
ORDER BY d.d;

-- name: OrderCountsByStatus :many
SELECT status, COUNT(*)::int AS count
FROM orders
WHERE created_at >= $1 AND created_at < $2
GROUP BY status
ORDER BY status;

-- name: OpenOrderCount :one
SELECT COUNT(*)::int AS open_orders
FROM orders
WHERE status IN ('pending', 'accepted', 'preparing', 'ready');

-- name: RecentOrders :many
SELECT * FROM orders
ORDER BY created_at DESC, id DESC
LIMIT $1;

-- name: PreparationQueueCount :one
SELECT COUNT(*)::int AS queue_size
FROM orders
WHERE status IN ('accepted', 'preparing');

-- name: OldestWaitingOrder :one
SELECT * FROM orders
WHERE status IN ('accepted', 'preparing')
ORDER BY COALESCE(accepted_at, created_at), id
LIMIT 1;

-- name: ExpenseTotal :one
SELECT COALESCE(SUM(amount), 0)::numeric(14,2)::text AS total
FROM expenses
WHERE date >= $1::date AND date < $2::date;

-- name: PurchaseCostTotal :one
SELECT COALESCE(SUM(pol.received_quantity * pol.unit_cost), 0)::numeric(14,2)::text AS total
FROM purchase_order_lines pol
JOIN purchase_orders po ON po.id = pol.purchase_order_id
WHERE po.received_at >= $1 AND po.received_at < $2;

-- name: ProductConsumption :many
SELECT p.name AS product_name, i.name AS inventory_item_name, i.unit,
       COALESCE(SUM(oi.quantity * r.quantity / r.yield), 0)::numeric(14,3)::text AS quantity
FROM order_items oi
JOIN orders o ON o.id = oi.order_id
JOIN product_recipes r ON r.product_id = oi.product_id
JOIN inventory_items i ON i.id = r.inventory_item_id
JOIN products p ON p.id = oi.product_id
WHERE o.created_at >= $1 AND o.created_at < $2 AND o.status <> 'cancelled'
GROUP BY p.name, i.name, i.unit
ORDER BY p.name, i.name;

-- name: StockMovementsInRange :many
SELECT id, inventory_item_id, quantity_delta, reason, note, recorded_by, created_at
FROM stock_movements
WHERE created_at >= $1 AND created_at < $2
ORDER BY created_at DESC, id DESC
LIMIT $3;
