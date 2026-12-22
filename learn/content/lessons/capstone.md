+++
title = "Putting it all together"
summary = "Answer the shop owner's questions, using everything the course has taught."

[[exercise]]
prompt = """
Which products have never been ordered? Show each one's `name`, and the
`name` of its category.
"""
solution = '''
SELECT p.name, c.name
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE NOT EXISTS (
  SELECT 1 FROM order_items oi WHERE oi.product_id = p.id
)
'''
hints = [
  "Never ordered means no row in `order_items`: NOT EXISTS, NOT IN, or a LEFT JOIN that finds nothing.",
  "Join `categories` for the category's name.",
]

[[exercise]]
prompt = """
Which customers have had every one of their orders delivered? Show the
`first_name` and `last_name` of each customer who has at least one order,
and whose orders all have the status `delivered`.
"""
solution = '''
SELECT c.first_name, c.last_name
FROM customers c
WHERE EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id)
  AND NOT EXISTS (
    SELECT 1 FROM orders o
    WHERE o.customer_id = c.id AND o.status <> 'delivered'
  )
'''
hints = [
  "Turn it around: these are the customers with no order that isn't delivered.",
  "NOT EXISTS finds those. Add EXISTS (or a join) so that customers with no orders at all stay out.",
  "Or GROUP BY the customer and keep the groups `HAVING SUM(status <> 'delivered') = 0`.",
]

[[exercise]]
prompt = """
Who are the three best customers? Show the `first_name`, `last_name` and
lifetime spend (the total of `quantity * unit_price` over all their order
items, leaving cancelled orders out) of the 3 customers who have spent the
most. Order by spend, highest first, then by customer `id`.
"""
ordered = true
solution = '''
SELECT c.first_name, c.last_name, SUM(oi.quantity * oi.unit_price) AS spent
FROM customers c
JOIN orders o       ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
WHERE o.status <> 'cancelled'
GROUP BY c.id, c.first_name, c.last_name
ORDER BY spent DESC, c.id
LIMIT 3
'''
hints = [
  "Join `customers` to `orders` to `order_items`, leave out the cancelled orders, and GROUP BY the customer.",
  "SUM the line totals, ORDER BY that sum DESC, and LIMIT 3.",
]

[[exercise]]
prompt = """
Which category is best rated? Among the categories whose products have at
least 5 reviews between them, find the one with the highest average
rating. Show its `name`, its number of reviews, and its average rating
rounded to 2 decimal places.
"""
solution = '''
SELECT c.name, COUNT(*) AS reviews, ROUND(AVG(r.rating), 2) AS avg_rating
FROM reviews r
JOIN products p   ON p.id = r.product_id
JOIN categories c ON c.id = p.category_id
GROUP BY c.id, c.name
HAVING COUNT(*) >= 5
ORDER BY AVG(r.rating) DESC
LIMIT 1
'''
hints = [
  "Join `reviews` to `products` to `categories`, and GROUP BY the category.",
  "HAVING keeps the categories with at least 5 reviews. Without it, Snacks wins with a perfect 5 from only 2 reviews.",
  "Then ORDER BY the average, highest first, and LIMIT 1.",
]

[[exercise]]
prompt = """
How has revenue built up? For each month that has an order which wasn't
cancelled, show the month as `YYYY-MM`, that month's revenue (the total of
`quantity * unit_price`, cancelled orders left out), and the running total
of revenue up to and including that month. Order by month.
"""
ordered = true
solution = '''
WITH monthly AS (
  SELECT strftime('%Y-%m', o.ordered_at) AS month,
         SUM(oi.quantity * oi.unit_price) AS revenue
  FROM orders o
  JOIN order_items oi ON oi.order_id = o.id
  WHERE o.status <> 'cancelled'
  GROUP BY month
)
SELECT month, revenue,
       SUM(revenue) OVER (ORDER BY month) AS running_total
FROM monthly
ORDER BY month
'''
hints = [
  "Start with revenue per month: `strftime('%Y-%m', ordered_at)`, a join to `order_items`, and GROUP BY.",
  "Put that in a CTE, then add the running total as `SUM(revenue) OVER (ORDER BY month)`.",
]

[[exercise]]
prompt = """
How soon do customers come back? For each customer with at least two
orders (counting every order, whatever its status), show `first_name`,
`last_name`, the date of their first order as `YYYY-MM-DD`, and the number
of days from the date of their first order to the date of their second.
Ignore the time of day: Ava ordered on 2025-01-08 and again on 2025-02-20,
which is 43 days. Quickest to return first; where two are tied, the one
with the lower customer `id` first.
"""
ordered = true
solution = '''
WITH numbered AS (
  SELECT customer_id, date(ordered_at) AS day,
         ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY ordered_at) AS n
  FROM orders
)
SELECT c.first_name, c.last_name, f.day AS first_order,
       julianday(s.day) - julianday(f.day) AS days_to_second
FROM customers c
JOIN numbered f ON f.customer_id = c.id AND f.n = 1
JOIN numbered s ON s.customer_id = c.id AND s.n = 2
ORDER BY days_to_second, c.id
'''
hints = [
  "Number each customer's orders in date order: `ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY ordered_at)`.",
  "Join that twice, once for order 1 and once for order 2. (Or use LEAD to put each order's next date beside it.)",
  "`julianday(second) - julianday(first)` counts the days. Take `date(ordered_at)` on both sides, so the time of day doesn't count.",
]

[[exercise]]
prompt = """
Two accounts become one. Ava Thompson (customer 1) and Mia Johnson
(customer 5) now live together, and want to keep only Ava's account. In one
transaction, make everything that points at customer 5 point at customer 1
instead, delete customer 5, and commit. Three columns in the shop hold a
customer's id: find all three.
"""
solution = '''
BEGIN;
UPDATE orders    SET customer_id = 1 WHERE customer_id = 5;
UPDATE reviews   SET customer_id = 1 WHERE customer_id = 5;
UPDATE customers SET referred_by = 1 WHERE referred_by = 5;
DELETE FROM customers WHERE id = 5;
COMMIT
'''
require = ["BEGIN", "COMMIT"]
verify = '''
SELECT id, first_name, referred_by FROM customers ORDER BY id;
SELECT id, customer_id FROM orders ORDER BY id;
SELECT id, customer_id FROM reviews ORDER BY id;
'''
hints = [
  "Two tables have a `customer_id`. The third column is in `customers` itself: who referred whom.",
  "Mia referred James, so customer 12's `referred_by` has to change, as well as the `customer_id` of Mia's orders and review.",
  "Three UPDATEs, then the DELETE, between BEGIN and COMMIT. The DELETE goes last, so that nothing ever points at a customer who isn't there.",
]
+++
You've now met most of the SQL that everyday work asks for: reading,
filtering, joining, grouping, window functions, changing data and defining
it. This last lesson is a set of questions the shop's owner might ask, and
one change to make. Each needs several of those ideas at once, and they're
harder than the other lessons' exercises, on purpose.

## How to approach a big query

Big queries are built up, not written in one go. A way that works:

1. **Say what one row of the answer is.** "One row per customer", "one row
   per month". That tells you what to GROUP BY, or which table to start
   FROM.
2. **Start small, and run it.** Get the right rows from one or two tables
   first, and look at them. Add a join and run it again. Is the row count
   what you expected?
3. **Name the steps.** When a query grows a second level (a total per
   month, then a running total of those), put the first step in a CTE and
   query that. Each step can then be run and checked on its own.
4. **Watch for the traps.** A join that multiplies rows before a SUM, an
   inner join that quietly drops rows with no match, a NULL inside NOT IN,
   a status you forgot to leave out.

Here's that process on a question that isn't one of the exercises: each
category's best-selling product, by units sold. First, the units sold of
each product:

```sql
SELECT p.category_id, p.name, SUM(oi.quantity) AS units
FROM order_items oi
JOIN orders o   ON o.id = oi.order_id
JOIN products p ON p.id = oi.product_id
WHERE o.status <> 'cancelled'
GROUP BY p.id;
```

That looks right: one row for each product that has sold. Now put it in a
CTE, rank the products within each category, and keep the top one:

```sql
WITH units AS (
  SELECT p.category_id, p.name, SUM(oi.quantity) AS units
  FROM order_items oi
  JOIN orders o   ON o.id = oi.order_id
  JOIN products p ON p.id = oi.product_id
  WHERE o.status <> 'cancelled'
  GROUP BY p.id
),
ranked AS (
  SELECT category_id, name, units,
         RANK() OVER (PARTITION BY category_id ORDER BY units DESC) AS r
  FROM units
)
SELECT c.name AS category, ranked.name AS product, ranked.units
FROM ranked
JOIN categories c ON c.id = ranked.category_id
WHERE ranked.r = 1
ORDER BY c.name, product;
```

Brewing gear shows two products, because the French Press and the
Gooseneck Kettle sold 3 each, and RANK gives ties the same rank.
ROW_NUMBER would pick one of them, with nothing to say which. When a
question doesn't say what to do with a tie, decide, and say so.

> **Tip.** On each exercise, **Expected result** shows the rows you're
> aiming for. Check your row count against it before chasing the values.

## When a program runs your SQL

Sooner or later your SQL will run from a program, with values that somebody
typed in. **Never paste those values into the statement's text.** Say the
shop's website looks a customer up like this:

```text
sql = "SELECT * FROM customers WHERE email = '" + typed + "'"
```

A visitor types `x' OR 'a' = 'a`, and this is what the database gets:

```sql
SELECT * FROM customers WHERE email = 'x' OR 'a' = 'a';
```

Every customer comes back. That's **SQL injection**, among the oldest and
commonest ways into a system, and the same mistake breaks the page for an
honest O'Brien. Put a **placeholder** in the statement instead, and hand the
value over beside it:

```text
query("SELECT * FROM customers WHERE email = ?", typed)
```

The database then takes the value as a value, and never reads it as SQL.
Every language's database library can do this. The mark is `?` in SQLite and
MySQL, and `$1`, `$2` in Postgres. It stands for a value only, not for the
name of a table or a column: when one of those has to vary, let the program
pick it from a list of its own.
