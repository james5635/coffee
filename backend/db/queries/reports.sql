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
