+++
title = "Combining results with UNION, INTERSECT and EXCEPT"
summary = "Stack the rows of two queries, or keep only the rows they share, or the ones they don't."

[[exercise]]
prompt = """
Make one list of everyone the shop knows: every customer and every
employee. Show two columns: the person's name (for a customer, their first
name, a space, then their last name), and the text `'customer'` or
`'employee'`. Combine two SELECTs with UNION or UNION ALL.
"""
solution = '''
SELECT first_name || ' ' || last_name, 'customer' FROM customers
UNION ALL
SELECT name, 'employee' FROM employees
'''
require = ["UNION"]
hints = [
  "Write one SELECT for customers and one for employees, each with two columns, and put UNION ALL between them.",
  "A constant can be a column: `SELECT name, 'employee' FROM employees`.",
  "`SELECT first_name || ' ' || last_name, 'customer' FROM customers UNION ALL SELECT name, 'employee' FROM employees`",
]

[[exercise]]
prompt = """
Which customers ordered in 2025 but haven't ordered in 2026? List their
`customer_id`. Count orders of any status. Use EXCEPT.
"""
solution = '''
SELECT customer_id FROM orders WHERE ordered_at < '2026-01-01'
EXCEPT
SELECT customer_id FROM orders WHERE ordered_at >= '2026-01-01'
'''
require = ["EXCEPT"]
hints = [
  "The shop's first order is from 2025, so `ordered_at < '2026-01-01'` means ordered in 2025.",
  "Take the customers who ordered in 2025, EXCEPT the customers who ordered in 2026.",
]

[[exercise]]
prompt = """
Which customers have bought both coffee beans and tea? List the
`customer_id` of everyone who has ordered a product from category 1
(Coffee beans) and also a product from category 2 (Tea). Use INTERSECT.
"""
solution = '''
SELECT o.customer_id
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
WHERE p.category_id = 1
INTERSECT
SELECT o.customer_id
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
WHERE p.category_id = 2
'''
require = ["INTERSECT"]
hints = [
  "Each side joins orders → order_items → products and picks out one category.",
  "`WHERE p.category_id = 1` can't be true at the same time as `= 2` on one row. That's why it takes two queries.",
  "Put INTERSECT between the coffee buyers and the tea buyers.",
]

[[exercise]]
prompt = """
Show Ava Thompson's (customer 1) activity, oldest first: one row for each
order she placed, with its `ordered_at` and the text `'order'`, and one row
for each review she wrote, with its `reviewed_on` and the text `'review'`.
Combine two SELECTs with UNION or UNION ALL, whichever is right here.
"""
solution = '''
SELECT ordered_at, 'order' FROM orders WHERE customer_id = 1
UNION ALL
SELECT reviewed_on, 'review' FROM reviews WHERE customer_id = 1
ORDER BY 1
'''
ordered = true
require = ["UNION"]
hints = [
  "One SELECT for her orders, one for her reviews, combined.",
  "She wrote two reviews on the same day, so the two review rows are identical. UNION would merge them; UNION ALL keeps both.",
  "ORDER BY goes once, at the very end, and sorts the combined rows: `ORDER BY 1` sorts by the first column.",
]
+++
A join puts tables side by side. A **set operation** stacks the results of
two queries on top of each other. Each query is a complete SELECT, and they
must return the same number of columns:

```sql
SELECT 'category' AS kind, name FROM categories
UNION ALL
SELECT 'product', name FROM products;
```

That's 25 rows: the 5 categories, then the 20 products. The result's column
names come from the first query. The second only has to line up with it.

## UNION and UNION ALL

**UNION ALL** keeps every row of both queries. **UNION** also removes
duplicates from the combined result, as DISTINCT would. Every customer who
has ordered or reviewed, each once:

```sql
SELECT customer_id FROM orders
UNION
SELECT customer_id FROM reviews;
```

Thirteen ids. With UNION ALL, it's 53 rows: one per order and one per
review, with most customers many times over.

Choose UNION ALL when the two sides can't overlap, or when you want the
repeats. It's also less work, since the database doesn't have to look for
duplicates. Choose UNION when you want each distinct row once.

Two queries on the *same* table joined by UNION are usually an OR in
disguise: `WHERE stock = 0 OR discontinued = 1` is simpler. Set operations
earn their place when the rows come from different tables, or from queries
too different to merge into one WHERE.

## A total under a report

UNION ALL is also how you put a line of totals under a grouped result: one
query makes the groups, the other the total. A column that is 0 for the
groups and 1 for the total keeps it at the bottom:

```sql
SELECT status, orders
FROM (
  SELECT status, COUNT(*) AS orders, 0 AS is_total
  FROM orders
  GROUP BY status
  UNION ALL
  SELECT 'total', COUNT(*), 1
  FROM orders
) AS report
ORDER BY is_total, status;
```

(Postgres and MySQL can add the total in the GROUP BY itself: look up
`ROLLUP`.)

## Matching columns

The columns pair up by position, not by name, so put them in the same order
on both sides. The two queries must have the same number of columns:

```text
SELECT id, name FROM products UNION SELECT name FROM categories;
-- error: SELECTs to the left and right of UNION do not have the same number of result columns
```

SQLite will stack a name on top of a price without complaint. Postgres
insists that the types of each column match, which catches columns you've
lined up in the wrong order.

## INTERSECT and EXCEPT

**INTERSECT** keeps the rows that both queries return. Customers who have
ordered *and* reviewed:

```sql
SELECT customer_id FROM orders
INTERSECT
SELECT customer_id FROM reviews;
```

**EXCEPT** keeps the rows of the first query that the second doesn't
return. Products that have been ordered but never reviewed:

```sql
SELECT product_id FROM order_items
EXCEPT
SELECT product_id FROM reviews;
```

Both compare whole rows, every column at once. That makes them good for
checking data. Is every review written by someone who bought that product?

```sql
SELECT customer_id, product_id FROM reviews
EXCEPT
SELECT o.customer_id, oi.product_id
FROM orders o
JOIN order_items oi ON oi.order_id = o.id;
```

No rows: every review pairs a customer with a product they ordered. Here an
empty result is the good news.

Like UNION, INTERSECT and EXCEPT return each distinct row once. And unlike
`=` and NOT IN, they treat two NULLs as the same value, so there is no NULL
trap: EXCEPT works where NOT IN would quietly return nothing.

## Sorting the result

ORDER BY sorts the combined result, so it comes once, at the very end. It
uses the first query's column names, or column positions:

```sql
SELECT 'category' AS kind, name FROM categories
UNION ALL
SELECT 'product', name FROM products
ORDER BY name;
```

An ORDER BY on the first query alone is an error ("ORDER BY clause should
come after UNION not before"). LIMIT, too, goes at the end and applies to
the whole result.

## FULL OUTER JOIN in MySQL

MySQL has no FULL OUTER JOIN, and UNION is how you build one there: the
LEFT JOIN gives every left row, the RIGHT JOIN every right row, and UNION
drops the pairs they both found.

```mysql
SELECT c.name, p.name
FROM categories c LEFT JOIN products p ON p.category_id = c.id AND p.price > 30
UNION
SELECT c.name, p.name
FROM categories c RIGHT JOIN products p ON p.category_id = c.id AND p.price > 30;
```

> **Dialects.** Postgres and SQLite have all three operations. MySQL has had
> INTERSECT and EXCEPT only since version 8.0.31, and Oracle spells EXCEPT
> `MINUS`. Postgres also has INTERSECT ALL and EXCEPT ALL, which keep
> duplicates; SQLite doesn't.
