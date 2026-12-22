+++
title = "Running totals and frames"
summary = "Running totals, moving averages, the row before and after, and the frame a window function sees."

[[exercise]]
prompt = """
Show how the payroll grew: every employee's `name`, `hired_on` and
`salary`, and the running total of salaries in the order people were hired
(the sum of this salary and every earlier hire's). Sort by `hired_on`. Use
a window function.
"""
solution = '''
SELECT name, hired_on, salary,
  SUM(salary) OVER (ORDER BY hired_on) AS payroll
FROM employees
ORDER BY hired_on
'''
ordered = true
require = ["OVER"]
hints = [
  "A SUM with an ORDER BY inside its OVER is a running total.",
  "`SUM(salary) OVER (ORDER BY hired_on)`, and `ORDER BY hired_on` at the end. No two people were hired on the same day.",
]

[[exercise]]
prompt = """
For every order, show its `id`, `customer_id` and `ordered_at`, and the
number of days since the same customer's previous order, in calendar days
(compare the dates, ignoring the time of day). A customer's first order
has NULL there. Sort by `customer_id`, then `ordered_at`. Use a window
function.
"""
solution = '''
SELECT id, customer_id, ordered_at,
  julianday(date(ordered_at))
    - julianday(date(LAG(ordered_at) OVER (PARTITION BY customer_id ORDER BY ordered_at)))
    AS days_since_last
FROM orders
ORDER BY customer_id, ordered_at
'''
ordered = true
require = ["OVER"]
hints = [
  "`LAG(ordered_at) OVER (PARTITION BY customer_id ORDER BY ordered_at)` is the customer's previous order date, NULL for their first.",
  "Days between two dates is a difference of `julianday()`s. Take each date through `date()` first to drop the time of day.",
  "`julianday(date(ordered_at)) - julianday(date(LAG(ordered_at) OVER (…)))`, with `ORDER BY customer_id, ordered_at` at the end.",
]

[[exercise]]
prompt = """
Leave out cancelled orders. For each of the others, show its `id`,
`ordered_at`, its total (the sum of `quantity * unit_price` over its
items), and the average of the totals of this order and the two orders
placed just before it (or fewer, for the first two orders), rounded to 2
decimal places. Sort by `ordered_at`. Use a window function.
"""
solution = '''
WITH totals AS (
  SELECT o.id, o.ordered_at, SUM(oi.quantity * oi.unit_price) AS total
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY o.id, o.ordered_at
)
SELECT id, ordered_at, total,
  ROUND(AVG(total) OVER (ORDER BY ordered_at
                         ROWS BETWEEN 2 PRECEDING AND CURRENT ROW), 2) AS moving_avg
FROM totals
ORDER BY ordered_at
'''
ordered = true
require = ["OVER"]
hints = [
  "First total each order in a CTE: join orders to order_items, leave out cancelled orders, GROUP BY the order.",
  "A frame of `ROWS BETWEEN 2 PRECEDING AND CURRENT ROW` is this row and the two before it. At the start there are fewer, and AVG averages what there is.",
  "`ROUND(AVG(total) OVER (ORDER BY ordered_at ROWS BETWEEN 2 PRECEDING AND CURRENT ROW), 2)`",
]

[[exercise]]
prompt = """
Show every product's `name` and `price`, and beside it the name of the most
expensive product in the same category. Use a window function.
"""
solution = '''
SELECT name, price,
  FIRST_VALUE(name) OVER (PARTITION BY category_id ORDER BY price DESC) AS dearest
FROM products
'''
require = ["OVER"]
hints = [
  "`FIRST_VALUE(name)` is the name on the first row of the window. Partition by category and order the window so the dearest comes first.",
  "`LAST_VALUE(name) OVER (… ORDER BY price)` looks right, but its frame stops at the current row, so it gives each product's own name.",
  "`FIRST_VALUE(name) OVER (PARTITION BY category_id ORDER BY price DESC)`",
]
+++
In the first window lesson, an ORDER BY inside OVER turned a COUNT into a
running count. This lesson is about what was going on there: each row's
window has edges, called its **frame**, and you can set them. That gives
you running totals, moving averages, and the value on the row before or
after this one.

## Running totals

`SUM(…) OVER (ORDER BY …)` adds up everything from the first row to this
one. Monthly revenue, and the revenue to date beside it:

```sql
WITH monthly AS (
  SELECT strftime('%Y-%m', o.ordered_at) AS month,
    SUM(oi.quantity * oi.unit_price) AS revenue
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY month
)
SELECT month, revenue,
  SUM(revenue) OVER (ORDER BY month) AS to_date
FROM monthly
ORDER BY month;
```

Add a PARTITION BY and the total starts again for each group: `SUM(…)
OVER (PARTITION BY customer_id ORDER BY ordered_at)` is each customer's
spending so far.

## The frame

When OVER has an ORDER BY, the default frame is "from the first row of the
partition up to this row". The catch is in the small print: up to this row
**and every row tied with it** in the ORDER BY. Two reviews written on the
same day both count each other:

```sql
SELECT id, reviewed_on,
  COUNT(*) OVER (ORDER BY reviewed_on) AS default_frame,
  COUNT(*) OVER (ORDER BY reviewed_on, id
                 ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS row_by_row
FROM reviews
ORDER BY reviewed_on, id;
```

Reviews 1 and 2 are both from 2025-01-20, so the default frame gives them
both 2. The second column sets its frame with **ROWS**, which counts
actual rows, so ties go in one at a time. With ROWS, give the ORDER BY a
tie-breaker (`id` here): it decides which of the tied rows comes first.

A frame is written `ROWS BETWEEN start AND end`, where each end is one of:

- `UNBOUNDED PRECEDING`: the first row of the partition
- `n PRECEDING`: n rows before this one
- `CURRENT ROW`
- `n FOLLOWING`: n rows after this one
- `UNBOUNDED FOLLOWING`: the last row of the partition

The default, when there's an ORDER BY, is `RANGE BETWEEN UNBOUNDED
PRECEDING AND CURRENT ROW`. RANGE is the mode that takes in the ties.

## Moving averages

A frame of a fixed size slides along with the row. A three-month moving
average smooths out a lumpy month:

```sql
WITH monthly AS (
  SELECT strftime('%Y-%m', o.ordered_at) AS month,
    SUM(oi.quantity * oi.unit_price) AS revenue
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY month
)
SELECT month, revenue,
  round(AVG(revenue) OVER (ORDER BY month
                           ROWS BETWEEN 2 PRECEDING AND CURRENT ROW), 2) AS three_month_avg
FROM monthly
ORDER BY month;
```

The first two months have fewer than two months before them, so their
frame is smaller, and AVG averages what's there. `ROWS BETWEEN 1 PRECEDING
AND 1 FOLLOWING` would center the window on the row instead.

## The row before, the row after: LAG and LEAD

`LAG(value)` is the value from the previous row in the window's order,
and `LEAD(value)` from the next. They ignore the frame. On the first row
there's nothing before, so LAG is NULL. Each month beside the one before
it:

```sql
WITH monthly AS (
  SELECT strftime('%Y-%m', ordered_at) AS month, COUNT(*) AS orders
  FROM orders
  GROUP BY month
)
SELECT month, orders,
  LAG(orders) OVER (ORDER BY month) AS last_month,
  orders - LAG(orders) OVER (ORDER BY month) AS change,
  LEAD(month) OVER (ORDER BY month) AS next_month
FROM monthly
ORDER BY month;
```

`LAG(value, n, default)` looks n rows back, and gives `default` instead of
NULL when there's no such row. With PARTITION BY, the previous row is the
previous one in the same partition: `LAG(ordered_at) OVER (PARTITION BY
customer_id ORDER BY ordered_at)` is the date of that customer's last
order.

## FIRST_VALUE and the LAST_VALUE trap

`FIRST_VALUE(value)` is the value on the first row of the frame, and
`LAST_VALUE(value)` on the last. Who was each department's first hire, and
who is its newest?

```sql
SELECT name, department, hired_on,
  FIRST_VALUE(name) OVER (PARTITION BY department ORDER BY hired_on) AS first_hire,
  LAST_VALUE(name)  OVER (PARTITION BY department ORDER BY hired_on) AS newest
FROM employees
ORDER BY department, hired_on;
```

`first_hire` is right. `newest` is just each employee's own name. The
default frame ends at the current row, so the last row of the frame *is*
the current row. Either order the window the other way and use
FIRST_VALUE, or make the frame the whole partition:

```sql
SELECT name, department, hired_on,
  LAST_VALUE(name) OVER (PARTITION BY department ORDER BY hired_on
                         ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS newest
FROM employees
ORDER BY department, hired_on;
```

## Naming a window: WINDOW

When several functions share a window, write it once in a **WINDOW**
clause, after HAVING and before ORDER BY, and refer to it by name:

```sql
SELECT name, department, hired_on,
  FIRST_VALUE(name) OVER w AS first_hire,
  LAST_VALUE(name)  OVER w AS newest,
  COUNT(*)          OVER w AS team_size
FROM employees
WINDOW w AS (PARTITION BY department ORDER BY hired_on
             ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING)
ORDER BY department, hired_on;
```

> **Tip.** RANGE can take a distance too, over a number:
> `COUNT(*) OVER (ORDER BY julianday(ordered_at) RANGE BETWEEN 30 PRECEDING
> AND CURRENT ROW)` counts the orders in the 30 days up to each one,
> however many rows that is.

> **Dialects.** Frames, LAG, LEAD, FIRST_VALUE, LAST_VALUE and the WINDOW
> clause are the same in Postgres, MySQL 8 and SQLite. Postgres and MySQL
> also take a RANGE distance over real dates:
> `RANGE BETWEEN INTERVAL '30 days' PRECEDING AND CURRENT ROW` (Postgres)
> or `INTERVAL 30 DAY PRECEDING` (MySQL).
