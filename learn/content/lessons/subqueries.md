+++
title = "Subqueries"
summary = "Put one query inside another: compare with a computed value, or test membership in a list."

[[exercise]]
prompt = """
List the `name` and `stock` of every product that has more units in stock
than the average product does.
"""
solution = '''
SELECT name, stock
FROM products
WHERE stock > (SELECT AVG(stock) FROM products)
'''
hints = [
  "`SELECT AVG(stock) FROM products` gives the average. Put that query, in parentheses, where the number would go.",
  "`WHERE stock > (SELECT AVG(stock) FROM products)`",
]

[[exercise]]
prompt = """
For every product, show its `name`, its `price`, and its price as a
percentage of the most expensive product's price, rounded to 1 decimal place.
The most expensive product itself shows `100.0`.
"""
solution = '''
SELECT name, price,
       ROUND(price * 100 / (SELECT MAX(price) FROM products), 1) AS pct_of_max
FROM products
'''
hints = [
  "`(SELECT MAX(price) FROM products)` is one value, and can go in the SELECT list like a number.",
  "Divide `price * 100` by it, and wrap the whole thing in `ROUND(…, 1)`.",
]

[[exercise]]
prompt = """
List the `name` of every product that appears on a cancelled order. Use IN
with a subquery.
"""
solution = '''
SELECT name
FROM products
WHERE id IN (
  SELECT product_id
  FROM order_items
  WHERE order_id IN (SELECT id FROM orders WHERE status = 'cancelled')
)
'''
require = ["IN"]
hints = [
  "Work from the inside out. `SELECT id FROM orders WHERE status = 'cancelled'` gives the cancelled orders.",
  "`order_items` turns order ids into product ids: `SELECT product_id FROM order_items WHERE order_id IN (…)`.",
  "Then `SELECT name FROM products WHERE id IN (…)` around that.",
]

[[exercise]]
prompt = """
List the `name` and `title` of every employee who manages nobody: no other
employee's `manager_id` is their `id`. Use NOT IN.
"""
solution = '''
SELECT name, title
FROM employees
WHERE id NOT IN (SELECT manager_id FROM employees WHERE manager_id IS NOT NULL)
'''
require = ["NOT IN"]
hints = [
  "`WHERE id NOT IN (SELECT manager_id FROM employees)` looks right. Run it: why are there no rows?",
  "Grace has no manager, so the list holds a NULL, and `id NOT IN (…, NULL)` is never true.",
  "Keep the NULL out of the list: add `WHERE manager_id IS NOT NULL` to the subquery.",
]
+++
Which products cost more than the average? You could work out the average
first, then write the number into a second query:

```sql
SELECT AVG(price) FROM products;
```

It's 20.85. But `WHERE price > 20.85` freezes today's number into the
query, and it's wrong the moment a price changes. Writing the aggregate
straight into WHERE doesn't work either. WHERE looks at one row at a time,
and an average needs all of them:

```text
SELECT name, price FROM products WHERE price > AVG(price);
-- error: misuse of aggregate function AVG()
```

A **subquery** solves it: a complete SELECT, in parentheses, inside another
statement. The inner query runs, and the outer one uses its result:

```sql
SELECT name, price
FROM products
WHERE price > (SELECT AVG(price) FROM products);
```

## Scalar subqueries

A subquery that returns one row with one column is a **scalar subquery**.
It stands for a single value, so it can go anywhere a value can: in WHERE,
in the SELECT list, in arithmetic.

```sql
SELECT name, price,
       price - (SELECT AVG(price) FROM products) AS vs_average
FROM products;
```

A common use is finding the rows that hold an extreme value. Who joined
most recently?

```sql
SELECT first_name, last_name, joined_on
FROM customers
WHERE joined_on = (SELECT MAX(joined_on) FROM customers);
```

Unlike `ORDER BY joined_on DESC LIMIT 1`, this returns every customer who
ties for the latest date, not just one of them.

A scalar subquery that finds no rows has the value NULL. One that finds
more than one row is a mistake, and engines differ in how they tell you.

> **Dialects.** SQLite quietly uses the first row of a scalar subquery that
> returns several. Postgres stops with "more than one row returned by a
> subquery used as an expression", and MySQL with "Subquery returns more
> than 1 row".

## IN (subquery)

A subquery that returns one column of many rows makes a list for IN. Which
customers have had an order cancelled?

```sql
SELECT first_name, last_name
FROM customers
WHERE id IN (SELECT customer_id FROM orders WHERE status = 'cancelled');
```

You could get the same people with a join. The difference: IN returns each
customer once, however many of their orders match, where a join returns
one row per matching order.

The subquery must return exactly one column, the one to compare with.
Subqueries can nest, too. Who has ordered the Burr Grinder (product 12)?

```sql
SELECT first_name, last_name
FROM customers
WHERE id IN (
  SELECT customer_id
  FROM orders
  WHERE id IN (SELECT order_id FROM order_items WHERE product_id = 12)
);
```

Read it from the inside out: the order lines for product 12 give order ids,
the orders give customer ids, and the customers give names.

## NOT IN, and the NULL trap

NOT IN keeps the rows whose value is not in the list. Customers who have
never ordered:

```sql
SELECT first_name, last_name
FROM customers
WHERE id NOT IN (SELECT customer_id FROM orders);
```

Now customers who have never referred anyone. `referred_by` holds the id of
every customer who did refer someone, so it looks like the same query:

```sql
SELECT first_name, last_name
FROM customers
WHERE id NOT IN (SELECT referred_by FROM customers);
```

No rows at all. This is the trap from the NULL lesson.
`id NOT IN (1, 3, NULL)` means `id <> 1 AND id <> 3 AND id <> NULL`, and
`id <> NULL` is never true. Most customers weren't referred by anyone, so `referred_by` is full of
NULLs, and one NULL in the list is enough to empty the result. Nothing
warns you: you just get an answer that is wrong.

Keep NULLs out of the list, and it works:

```sql
SELECT first_name, last_name
FROM customers
WHERE id NOT IN (SELECT referred_by FROM customers WHERE referred_by IS NOT NULL);
```

`orders.customer_id` is NOT NULL, which is why the first NOT IN was safe.
Before you write NOT IN over a column, ask whether it can hold a NULL. The
next lesson's NOT EXISTS doesn't have this problem at all.
