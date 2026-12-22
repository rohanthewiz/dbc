+++
title = "Keeping unmatched rows with LEFT JOIN"
summary = "Keep every row of the first table, matched or not, and find the rows that have no match."

[[exercise]]
prompt = "List the `name` of every product that has never been ordered. Use LEFT JOIN."
solution = '''
SELECT p.name
FROM products p
LEFT JOIN order_items oi ON oi.product_id = p.id
WHERE oi.order_id IS NULL
'''
require = ["LEFT JOIN"]
hints = [
  "Start from `products` and LEFT JOIN `order_items` on the product.",
  "A product nobody ordered gets NULL in every `order_items` column.",
  "`WHERE oi.order_id IS NULL`",
]

[[exercise]]
prompt = """
List the `first_name` and `last_name` of every customer who has never
written a review. Use LEFT JOIN.
"""
solution = '''
SELECT c.first_name, c.last_name
FROM customers c
LEFT JOIN reviews r ON r.customer_id = c.id
WHERE r.id IS NULL
'''
require = ["LEFT JOIN"]
hints = [
  "`reviews.customer_id` says who wrote each review.",
  "LEFT JOIN `reviews` to `customers`, and keep the rows where the review side is NULL: `r.id IS NULL`.",
]

[[exercise]]
prompt = """
For every customer, show their `first_name` and `last_name` and the number
of reviews they have written. Customers who have written none must show `0`.
Use LEFT JOIN.
"""
solution = '''
SELECT c.first_name, c.last_name, count(r.id) AS reviews
FROM customers c
LEFT JOIN reviews r ON r.customer_id = c.id
GROUP BY c.id, c.first_name, c.last_name
'''
require = ["LEFT JOIN"]
hints = [
  "LEFT JOIN `reviews` to `customers`, then GROUP BY the customer.",
  "`count(*)` gives 1 for a customer with no reviews, since their row is still there. Count a column of `reviews` instead.",
  "`count(r.id)` skips the NULLs, so it gives 0.",
]

[[exercise]]
prompt = """
For every product, show its `name` and the number of 5-star reviews it has
(`rating = 5`). Products with no 5-star reviews must show `0`.
Use LEFT JOIN.
"""
solution = '''
SELECT p.name, count(r.id) AS five_star
FROM products p
LEFT JOIN reviews r ON r.product_id = p.id AND r.rating = 5
GROUP BY p.id, p.name
'''
require = ["LEFT JOIN"]
hints = [
  "If you test `r.rating = 5` in WHERE, products without a 5-star review drop out. Every product has to stay.",
  "Put the rating test in the ON, so it decides which reviews count as a match: `ON r.product_id = p.id AND r.rating = 5`.",
  "Then GROUP BY the product and `count(r.id)`.",
]
+++
An inner join keeps only the rows that found a partner. Join customers to
their orders, and three customers vanish: Ethan, Harper and Henry have never
ordered anything.

```sql
SELECT c.id, c.first_name, o.id AS order_id, o.status
FROM customers c
JOIN orders o ON o.customer_id = c.id
ORDER BY c.id;
```

## LEFT JOIN

**LEFT JOIN** keeps every row of the table on its left (the one named
before the JOIN), whether it has a match or not. Where there is no match,
the columns of the right-hand table are NULL:

```sql
SELECT c.id, c.first_name, o.id AS order_id, o.status
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
ORDER BY c.id;
```

Now there are 34 rows: the 31 orders, plus one row each for customers 10,
15 and 16, with NULL for `order_id` and `status`. `LEFT OUTER JOIN` means
the same; the OUTER is optional.

Which table is on the left matters. `orders LEFT JOIN customers` keeps
every order, and since every order has a customer, it gives the same rows
as an inner join.

## Rows with no match

Those NULLs are how you find what's missing. Keep only the rows where the
right side found nothing:

```sql
SELECT c.id, c.first_name, c.last_name
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.id IS NULL;
```

Test a column that is never NULL in a real row, such as the right table's
primary key. `o.shipped_on IS NULL` would be a mistake: it would also catch
customers whose order hasn't shipped yet, since that column is NULL in real
orders too.

The same pattern finds the products nobody has reviewed:

```sql
SELECT p.id, p.name
FROM products p
LEFT JOIN reviews r ON r.product_id = p.id
WHERE r.id IS NULL;
```

## ON or WHERE?

Say you want every customer, with their cancelled orders if they have any.
The natural first try puts the status test in WHERE:

```sql
SELECT c.first_name, o.id AS order_id
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.status = 'cancelled';
```

Only three rows come back. WHERE runs after the join, and for a customer
with no cancelled order, `o.status` is another status or NULL, so the row is
thrown away. A WHERE condition on the right table quietly turns a LEFT JOIN
back into an inner join.

Put the condition in ON instead. ON decides which rows count as a match,
and the LEFT JOIN then keeps every customer either way:

```sql
SELECT c.first_name, o.id AS order_id
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'cancelled';
```

Sixteen rows: one per customer, with an order id for Mia, James and Lucas
and NULL for everyone else.

The rule of thumb: in a LEFT JOIN, conditions on the right table go in ON,
and conditions on the left table go in WHERE. A left-table condition in ON
filters nothing: the rows that fail it just find no match, and come back
anyway with NULLs. The `IS NULL` test of the last section is different: it
goes in WHERE, because its whole point is to look at the result of the join.

## Counting after a LEFT JOIN

How many orders has each customer placed, counting the ones who placed
none?

```sql
SELECT c.first_name, count(*) AS joined_rows, count(o.id) AS orders
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
GROUP BY c.id, c.first_name;
```

`count(*)` counts rows, and Ethan has one, NULLs and all, so it says 1.
`count(o.id)` counts the values of `o.id` that aren't NULL, so it says 0.
After a LEFT JOIN, count a column of the right-hand table.

## RIGHT and FULL OUTER JOIN

**RIGHT JOIN** is LEFT JOIN with the roles swapped: it keeps every row of
the table on the right. This gives the same rows as
`customers c LEFT JOIN orders o`:

```sql
SELECT c.first_name, o.id AS order_id
FROM orders o
RIGHT JOIN customers c ON c.id = o.customer_id;
```

Most people write LEFT JOIN, with the table they want to keep first, so the
query starts from the thing it's about.

**FULL OUTER JOIN** keeps the unmatched rows of both sides. With the shop's
foreign keys it seldom has anything to add (every product has a category),
so to see it work, this one pairs each category with only its products over
30. The categories with none come back with a NULL product, and the products
that found no partner come back with a NULL category:

```sql
SELECT c.name AS category, p.name AS product
FROM categories c
FULL OUTER JOIN products p ON p.category_id = c.id AND p.price > 30;
```

> **Dialects.** Postgres has RIGHT and FULL OUTER JOIN, and SQLite has had
> them since version 3.39 (2022). MySQL has RIGHT JOIN but no FULL OUTER
> JOIN: there you combine a LEFT JOIN and a RIGHT JOIN with UNION, which a
> later lesson covers.
