+++
title = "Joining three or more tables"
summary = "Chain joins along the keys, total across them, and watch for rows that multiply."

[[exercise]]
prompt = """
For every review, show the `name` of the product it's about, the
`first_name` and `last_name` of the customer who wrote it, and its `rating`.
"""
solution = '''
SELECT p.name, c.first_name, c.last_name, r.rating
FROM reviews r
JOIN products p ON p.id = r.product_id
JOIN customers c ON c.id = r.customer_id
'''
hints = [
  "A review points at two tables: `product_id` at a product, `customer_id` at a customer.",
  "Start `FROM reviews r` and add one JOIN for each: `JOIN products p ON p.id = r.product_id`, then the same for customers.",
]

[[exercise]]
prompt = """
List the `name` of every product that has been delivered to a customer in
Seattle (orders whose `status` is `'delivered'`), each product once.
"""
solution = '''
SELECT DISTINCT p.name
FROM customers c
JOIN orders o ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
WHERE c.city = 'Seattle' AND o.status = 'delivered'
'''
hints = [
  "The path is customers → orders → order_items → products: three joins.",
  "Filter with `c.city = 'Seattle' AND o.status = 'delivered'`.",
  "Several Seattle customers bought some of the same products. `SELECT DISTINCT p.name` lists each once.",
]

[[exercise]]
prompt = """
Revenue by category: for each category, show its `name` and the money taken
for its products (`quantity` times `unit_price`, the price actually paid),
leaving out cancelled orders. Highest revenue first, ties by name.
"""
solution = '''
SELECT cat.name, SUM(oi.quantity * oi.unit_price) AS revenue
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
JOIN categories cat ON cat.id = p.category_id
WHERE o.status <> 'cancelled'
GROUP BY cat.name
ORDER BY revenue DESC, cat.name
'''
ordered = true
hints = [
  "You need four tables: orders (for the status), order_items (for the money), products and categories (for the name).",
  "Use `oi.unit_price`, not `p.price`: some lines were sold at a discount.",
  "`WHERE o.status <> 'cancelled'`, then `GROUP BY cat.name` and `SUM(oi.quantity * oi.unit_price)`.",
]

[[exercise]]
prompt = """
For every product, show its `name`, the number of orders it appears on, and
the number of reviews it has. Products with no orders or no reviews must
show `0`. Count orders of any status.
"""
solution = '''
SELECT p.name,
       count(DISTINCT oi.order_id) AS orders,
       count(DISTINCT r.id) AS reviews
FROM products p
LEFT JOIN order_items oi ON oi.product_id = p.id
LEFT JOIN reviews r ON r.product_id = p.id
GROUP BY p.id, p.name
'''
hints = [
  "Every product must stay, so LEFT JOIN both `order_items` and `reviews` to `products`.",
  "With both joined, each order line is paired with each review of the same product, and plain counts come out too big.",
  "`count(DISTINCT oi.order_id)` and `count(DISTINCT r.id)` count each order and each review once.",
]
+++
A query can join as many tables as it needs. Each JOIN adds one table, and
its ON links it to a table already in the query. To see what a customer
bought, follow the keys from customers through to products:

```text
customers -< orders -< order_items >- products >- categories
```

Read `-<` as "one to many": one customer has many orders, and one order has
many items. Each item has one product, and each product one category.

## A chain of joins

Here is everything Ava Thompson has ordered:

```sql
SELECT o.id AS order_id, o.ordered_at, p.name, oi.quantity
FROM customers c
JOIN orders o ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
WHERE c.first_name = 'Ava' AND c.last_name = 'Thompson'
ORDER BY o.ordered_at, p.name;
```

Think of the joins as happening one at a time, top to bottom. `customers`
joined to `orders` gives one row per order, with its customer. Joining
`order_items` to that gives one row per order line. Joining `products`
adds the product's name to each line. Each ON uses a table that is already
in the query, which is why the order of the JOIN lines follows the path of
the keys.

You don't have to select columns from every table you join. Here
`customers` is only there so that WHERE can find Ava by name.

## Totals across joins

Aggregates work over the joined rows like over any others. How much has
each customer spent?

```sql
SELECT c.first_name, c.last_name, SUM(oi.quantity * oi.unit_price) AS spent
FROM customers c
JOIN orders o ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
WHERE o.status <> 'cancelled'
GROUP BY c.id, c.first_name, c.last_name
ORDER BY spent DESC;
```

Two choices there matter. The money is `oi.unit_price`, what the customer
paid, not `products.price`, the list price: they differ on discounted lines.
And cancelled orders are left out, since nobody paid for them. Get either
wrong and the totals still look plausible, which is what makes the mistake
easy to miss.

## LEFT JOIN in a chain

To keep customers who have no orders, LEFT JOIN `orders`. But then every
join further down the same path must be a LEFT JOIN too. An inner join to
`order_items` needs a real order to match, the NULL row of a customer
without orders matches nothing, and the customer is dropped again:

```sql
SELECT c.first_name, o.id AS order_id, oi.product_id
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
LEFT JOIN order_items oi ON oi.order_id = o.id
WHERE c.id IN (1, 10);
```

Change the second LEFT JOIN to JOIN, and Ethan (customer 10) disappears.

## When rows multiply

A chain is safe: each order line belongs to one order, which belongs to one
customer, so the result has one row per order line. The trouble starts when
you join two tables that *each* have many rows for the same parent row.

A product has many order lines, and it also has many reviews. Join both to
`products`, and the database pairs every line with every review of the same
product:

```sql
SELECT p.name, oi.order_id, r.id AS review_id
FROM products p
JOIN order_items oi ON oi.product_id = p.id
JOIN reviews r ON r.product_id = p.id
WHERE p.id = 1;
```

House Blend has 7 order lines and 2 reviews, so that's 7 × 2 = 14 rows:
every line appears twice and every review seven times. Any total taken over
those rows is wrong:

```sql
SELECT p.name, SUM(oi.quantity) AS units, count(r.id) AS reviews
FROM products p
JOIN order_items oi ON oi.product_id = p.id
JOIN reviews r ON r.product_id = p.id
WHERE p.id = 1
GROUP BY p.name;
```

It says 30 units and 14 reviews. The truth is 15 units and 2 reviews. The
query runs without complaint, which is what makes this trap dangerous.

There are two ways out:

- For a count, count distinct keys: `count(DISTINCT r.id)` counts each
  review once, however many times it repeats.
- For a sum, DISTINCT doesn't help. Two lines that both sold 2 units are
  different lines, so `SUM(DISTINCT quantity)` would undercount. Total each
  child table on its own first, then join the totals. The lesson on
  subqueries in FROM shows how; until then, ask one child table per query.

> **Tip.** When a total looks too big, count the rows behind it. If one
> product has 14 rows where you expected 7, something is multiplying them.
