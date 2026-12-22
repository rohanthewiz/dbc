+++
title = "Combining tables with JOIN"
summary = "Match the rows of two tables on a key, so a product comes with its category's name."

[[exercise]]
prompt = """
For every cancelled order (`status` is `'cancelled'`), show the order's `id`
and `ordered_at`, then the `first_name` and `last_name` of the customer who
placed it.
"""
solution = '''
SELECT o.id, o.ordered_at, c.first_name, c.last_name
FROM orders o
JOIN customers c ON c.id = o.customer_id
WHERE o.status = 'cancelled'
'''
hints = [
  "`orders.customer_id` holds the `id` of the customer who placed the order.",
  "Both tables have an `id` column, so say which one you mean: `o.id`.",
  "`FROM orders o JOIN customers c ON c.id = o.customer_id WHERE o.status = 'cancelled'`",
]

[[exercise]]
prompt = """
List the `name` and `price` of every product in the category named
`Brewing gear`, most expensive first (ties by name). Find the category by its
name, with a join, rather than by its id.
"""
solution = '''
SELECT p.name, p.price
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE c.name = 'Brewing gear'
ORDER BY p.price DESC, p.name
'''
ordered = true
require = ["JOIN"]
hints = [
  "Join `categories` to `products`, then filter on the category's `name` in WHERE.",
  "`WHERE c.name = 'Brewing gear'`, and sort with `ORDER BY p.price DESC, p.name`.",
]

[[exercise]]
prompt = """
Some order lines were sold for less than the product's list price. Show each
such line's `order_id`, the product's `name`, its list `price`, and the
`unit_price` that was paid.
"""
solution = '''
SELECT oi.order_id, p.name, p.price, oi.unit_price
FROM order_items oi
JOIN products p ON p.id = oi.product_id
WHERE oi.unit_price < p.price
'''
hints = [
  "`price` is in `products` and `unit_price` is in `order_items`: join them on the product.",
  "Once they are joined, WHERE can compare a column of one table with a column of the other.",
  "`WHERE oi.unit_price < p.price`",
]

[[exercise]]
prompt = """
For each category, show its `name` and how many products it has. Put the
category with the most products first, and break ties by category name.
"""
solution = '''
SELECT c.name, count(*) AS products
FROM categories c
JOIN products p ON p.category_id = c.id
GROUP BY c.name
ORDER BY products DESC, c.name
'''
ordered = true
hints = [
  "Join the two tables, then GROUP BY the category's name.",
  "`count(*)` counts the joined rows in each group: one per product.",
  "`ORDER BY count(*) DESC, c.name`",
]
+++
The shop keeps each fact in one place. A category's name is stored once, in
`categories`. A product doesn't repeat that name: it holds the category's
`id` in its own `category_id` column.

```sql
SELECT name, category_id FROM products;
```

## Why the data is split

Suppose every product carried the text `'Coffee beans'` instead. Renaming
the category would mean changing five rows, and missing one would leave two
spellings of the same category. Storing the name once, and pointing at it
from everywhere else, means there is only one copy to keep right. Designers
call this **normalization**. (The lesson on designing tables, much later,
shows how to split a table yourself.)

Two words you'll meet everywhere:

- A **primary key** is the column that identifies each row of a table, such
  as `categories.id`. No two rows share a value.
- A **foreign key** is a column that holds another table's key, such as
  `products.category_id`. It says "this row belongs to that one".

The rest of the shop works the same way: `orders.customer_id` points at a
customer, and `order_items.order_id` and `order_items.product_id` point at
an order and a product.

## JOIN … ON

To see each product beside its category's name, **join** the two tables.
JOIN pairs each row of one table with each row of the other for which the
ON condition is true:

```sql
SELECT products.name, categories.name
FROM products
JOIN categories ON categories.id = products.category_id;
```

Read it as: for each product, find the category whose `id` equals the
product's `category_id`, and put the two rows side by side. Every product
has exactly one category, so you get 20 rows, one per product.

ON can hold any condition, but it is nearly always "this key equals that
foreign key". Get it wrong (`categories.id = products.id`) and the query
still runs, pairing rows that have nothing to do with each other. When a
join's result looks odd, check the ON first.

## Aliases

Writing `products.` and `categories.` in front of every column gets long.
Give each table a short **alias** after its name, and use the alias from
then on:

```sql
SELECT p.name AS product, c.name AS category
FROM products AS p
JOIN categories AS c ON c.id = p.category_id;
```

The `AS` is optional, and `FROM products p` is how most people write it.
Once a table has an alias, use it: in the query above, `products.name`
would be an error.

## Ambiguous columns

Both tables have a column called `id` and one called `name`. Ask for `name`
alone, and the database can't tell which one you mean:

```text
SELECT name FROM products p JOIN categories c ON c.id = p.category_id;
-- error: ambiguous column name: name
```

Put the alias in front (`p.name`) to say which. A column that only one of
the tables has, like `price`, works without one, but in a join it's good
practice to qualify every column anyway. Then a reader can see where each
column comes from without knowing both tables by heart.

The result has the same problem: two columns both called `name`. That is
why the example above renames them with AS.

## Order items and products

`order_items` says which product each line of an order is for, by
`product_id`. Join it to `products` to see names:

```sql
SELECT oi.order_id, p.name, oi.quantity, oi.unit_price, p.price
FROM order_items oi
JOIN products p ON p.id = oi.product_id
WHERE oi.order_id = 21;
```

Order 21 was placed on Black Friday. `unit_price` is what the customer
paid, `price` is the product's list price, and here they differ. As the
example shows, a WHERE after a join can test columns of either table.

## Only matching rows

JOIN is short for **INNER JOIN**: it keeps only the pairs that match. A row
with no partner on the other side doesn't appear at all. Two products,
Oolong Reserve and Cold Brew Kit (ids 19 and 20), have never been ordered,
so this has no row for them:

```sql
SELECT p.id, p.name, oi.order_id
FROM products p
JOIN order_items oi ON oi.product_id = p.id
ORDER BY p.id DESC;
```

The next lesson shows how to keep them.

## USING

When the two columns have the same name, `USING (column)` is shorthand for
the equality, and the shared column appears once in the result. In a schema
where both tables call the column `product_id`, these two mean the same:

```text
SELECT * FROM stock s JOIN prices p ON p.product_id = s.product_id;
SELECT * FROM stock JOIN prices USING (product_id);
```

The shop names each primary key `id` and each foreign key `…_id`, so the
names never match and USING doesn't fit its joins. You'll meet it in
schemas that use the same name on both sides.

**NATURAL JOIN** goes a step further, and joins on *every* column name the
two tables share, without saying which. Leave it alone. `customers` and
`orders` both have an `id`, so `customers NATURAL JOIN orders` pairs customer
1 with order 1, customer 2 with order 2 and so on, and reports no error. Even
one that works today changes its meaning on the day somebody adds a column
whose name is in both.

## The comma style

Older SQL lists the tables with commas, and puts the join condition in
WHERE:

```sql
SELECT p.name, c.name
FROM products p, categories c
WHERE c.id = p.category_id;
```

It gives the same rows, and you'll still see it in old code. Prefer JOIN …
ON: each table's link sits right beside the table, WHERE is left for
filtering, and in a five-table query you can see at once which condition
joins what. With commas, a forgotten condition is no error. You silently
get every product paired with every category: 100 rows.

> **Dialects.** SQLite and MySQL also accept a JOIN with no ON, and pair
> every row with every row. Postgres refuses it, which catches the mistake.
