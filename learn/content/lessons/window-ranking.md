+++
title = "Ranking rows"
summary = "Number and rank rows with ROW_NUMBER, RANK, DENSE_RANK and NTILE, and pick the top rows of each group."

[[exercise]]
prompt = """
Show every employee's `name` and `salary`, and their rank by salary: 1 for
the highest paid. Sort by salary, highest first. Use a window function.
"""
solution = '''
SELECT name, salary, RANK() OVER (ORDER BY salary DESC) AS salary_rank
FROM employees
ORDER BY salary DESC
'''
ordered = true
require = ["OVER"]
hints = [
  "`RANK() OVER (ORDER BY …)` numbers the rows in that order. No two salaries are the same, so ROW_NUMBER gives the same answer.",
  "Highest first is `ORDER BY salary DESC`, inside the OVER and again at the end of the query.",
]

[[exercise]]
prompt = """
Rank the products that have sold by units sold (the sum of `quantity` over
all of `order_items`), most first, with `RANK()`: tied products share a
rank, and the rank after a tie skips ahead. Show each product's `name`,
its units sold and its rank, sorted by units sold (most first), then by
name.
"""
solution = '''
SELECT p.name,
  SUM(oi.quantity) AS units,
  RANK() OVER (ORDER BY SUM(oi.quantity) DESC) AS units_rank
FROM products p
JOIN order_items oi ON oi.product_id = p.id
GROUP BY p.id, p.name
ORDER BY units DESC, p.name
'''
ordered = true
require = ["OVER"]
hints = [
  "Join products to order_items and GROUP BY the product: `SUM(oi.quantity)` is its units sold.",
  "A window runs after GROUP BY, so it can rank by an aggregate: `RANK() OVER (ORDER BY SUM(oi.quantity) DESC)`.",
  "End with `ORDER BY units DESC, p.name`.",
]

[[exercise]]
prompt = """
Split the products into four price bands of equal size with `NTILE`: band 1
for the cheapest quarter of the products, up to band 4 for the dearest.
Show each product's `name`, `price` and band, cheapest first.
"""
solution = '''
SELECT name, price, NTILE(4) OVER (ORDER BY price) AS band
FROM products
ORDER BY price
'''
ordered = true
require = ["NTILE"]
hints = [
  "`NTILE(4)` deals the rows, in the window's order, into 4 buckets numbered 1 to 4.",
  "`NTILE(4) OVER (ORDER BY price)`, and `ORDER BY price` at the end. No two products have the same price.",
]

[[exercise]]
prompt = """
Find the most expensive product in each category: show the category's
`name`, the product's `name` and its `price`. Use a window function.
"""
solution = '''
WITH ranked AS (
  SELECT category_id, name, price,
    ROW_NUMBER() OVER (PARTITION BY category_id ORDER BY price DESC) AS rn
  FROM products
)
SELECT c.name, r.name, r.price
FROM ranked r
JOIN categories c ON c.id = r.category_id
WHERE r.rn = 1
'''
require = ["OVER"]
hints = [
  "Number the products within each category, dearest first: `ROW_NUMBER() OVER (PARTITION BY category_id ORDER BY price DESC)`.",
  "WHERE can't see a window function, so number them in a CTE (or a derived table), and filter outside it.",
  "`… FROM ranked r JOIN categories c ON c.id = r.category_id WHERE r.rn = 1`",
]
+++
"Which three products sell best?" is easy: ORDER BY and LIMIT. "Which
product sells best *in each category*?" is not, because LIMIT works on
the whole result, not on each group. The ranking window functions answer
that, and they give each row its place in an order, which reports often
show anyway.

## ROW_NUMBER

`ROW_NUMBER()` numbers the rows 1, 2, 3 in the window's order. It takes
no argument: what it counts is set by the OVER.

```sql
SELECT name, price,
  ROW_NUMBER() OVER (ORDER BY price DESC) AS by_price
FROM products
ORDER BY by_price;
```

Add a PARTITION BY and the numbering starts again at 1 in each
partition:

```sql
SELECT category_id, name, price,
  ROW_NUMBER() OVER (PARTITION BY category_id ORDER BY price DESC) AS in_category
FROM products
ORDER BY category_id, in_category;
```

## Ties: RANK and DENSE_RANK

What should happen when two rows tie? Count each customer's orders, and
the three functions answer differently:

```sql
SELECT customer_id,
  COUNT(*) AS orders,
  ROW_NUMBER() OVER (ORDER BY COUNT(*) DESC, customer_id) AS row_num,
  RANK()       OVER (ORDER BY COUNT(*) DESC) AS rnk,
  DENSE_RANK() OVER (ORDER BY COUNT(*) DESC) AS dense_rnk
FROM orders
GROUP BY customer_id
ORDER BY orders DESC, customer_id;
```

- **ROW_NUMBER** gives every row a different number, even in a tie.
- **RANK** gives tied rows the same rank, then skips: two customers tie for
  2nd, so the next is 4th. It's how a race is ranked.
- **DENSE_RANK** gives tied rows the same rank and doesn't skip: after the
  two 2nds comes 3rd.

ROW_NUMBER has to break a tie somehow, and if the window's ORDER BY
doesn't say how, the database picks, and may pick differently next time.
That's why the query above orders its ROW_NUMBER by `COUNT(*) DESC,
customer_id`: the customer id settles the ties. Whenever numbers from
ROW_NUMBER matter, give its ORDER BY a tie-breaker.

## NTILE

`NTILE(n)` deals the rows, in order, into n buckets of (nearly) the same
size, and gives each row its bucket's number. It's how you split
customers into quartiles, or staff into pay bands:

```sql
SELECT name, salary,
  NTILE(3) OVER (ORDER BY salary DESC) AS pay_band
FROM employees;
```

Eleven employees don't split evenly into three, so the first two bands
get four people each and the last gets three.

## The top rows of each group

Here's the question from the start, in a form you can try: each
customer's first order. Number each customer's orders by date, and keep
the ones numbered 1. The obvious way doesn't work:

```text
SELECT id, customer_id, ordered_at,
  ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY ordered_at) AS rn
FROM orders
WHERE rn = 1;
-- misuse of aliased window function rn
```

The reason is the order a query is worked out in. It isn't the order it is
written in:

1. FROM and the joins, then WHERE
2. GROUP BY, then HAVING
3. the window functions
4. the SELECT list, then ORDER BY and LIMIT

WHERE runs at step 1, long before any window function has a value. So
number the rows in a CTE, and filter in the query outside it, where `rn`
is an ordinary column:

```sql
WITH numbered AS (
  SELECT id, customer_id, ordered_at,
    ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY ordered_at) AS rn
  FROM orders
)
SELECT customer_id, id AS first_order, ordered_at
FROM numbered
WHERE rn = 1;
```

`WHERE rn <= 3` gives each customer's first three orders instead. Choose
the function by what a tie should do: with ROW_NUMBER, exactly one row
per group comes back. With RANK, `rn = 1` keeps every row tied for first.

> **Dialects.** ROW_NUMBER, RANK, DENSE_RANK and NTILE work the same in
> Postgres, MySQL 8 and SQLite. Some databases (Snowflake, BigQuery,
> DuckDB) have a `QUALIFY` clause, a WHERE for window functions, which
> saves the CTE: `QUALIFY ROW_NUMBER() OVER (…) = 1`. Postgres has
> `DISTINCT ON (customer_id)` for the top row per group.
