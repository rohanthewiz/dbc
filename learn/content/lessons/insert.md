+++
title = "Adding rows with INSERT"
summary = "Add new rows to a table: one, several at once, or a query's worth."

[[exercise]]
prompt = """
The shop is starting to sell gift cards. Add a category with `id` 6 and
`name` `Gift cards`.
"""
solution = "INSERT INTO categories (id, name) VALUES (6, 'Gift cards')"
verify = '''
SELECT id, name FROM categories ORDER BY id;
'''
hints = [
  "`INSERT INTO categories (id, name) VALUES (…)`: the columns, then their values in the same order.",
  "Text goes in single quotes: `VALUES (6, 'Gift cards')`.",
]

[[exercise]]
prompt = """
Two teas are on their way: `Rooibos` (`id` 21, `price` 8.25) and `Jasmine
Pearls` (`id` 22, `price` 14.00), both in the Tea category (`category_id`
2). They haven't arrived yet, so leave `stock` and `discontinued` out and
let their defaults fill them in. Add both with one INSERT.
"""
solution = '''
INSERT INTO products (id, name, category_id, price)
VALUES
  (21, 'Rooibos', 2, 8.25),
  (22, 'Jasmine Pearls', 2, 14.00)
'''
verify = '''
SELECT id, name, category_id, price, stock, discontinued FROM products ORDER BY id;
'''
hints = [
  "List only the columns you give values for: `id`, `name`, `category_id`, `price`.",
  "One VALUES can hold several rows, separated by commas: `VALUES (21, …), (22, …)`.",
]

[[exercise]]
prompt = """
A new customer has signed up: Maya Singh, `maya.singh@example.com`, from
Austin, USA. She joined on `2026-06-20` and nobody referred her. Add her to
`customers`, and let the database pick her `id`.
"""
solution = '''
INSERT INTO customers (first_name, last_name, email, city, country, joined_on)
VALUES ('Maya', 'Singh', 'maya.singh@example.com', 'Austin', 'USA', '2026-06-20')
'''
verify = '''
SELECT id, first_name, last_name, email, city, country, joined_on, referred_by FROM customers ORDER BY id;
'''
hints = [
  "Leave `id` out of the column list, and SQLite gives the row the next number.",
  "`referred_by` can be left out too: it has no default, so it gets NULL.",
]

[[exercise]]
prompt = """
Order 30 (still `placed`) adds 2 of every Tea product (`category_id` 2)
that has at least 20 in stock, each at its current list price. Add those
order items with one INSERT … SELECT: `order_id` 30, the product's `id` as
`product_id`, `quantity` 2, and the product's `price` as `unit_price`.
"""
solution = '''
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
SELECT 30, id, 2, price
FROM products
WHERE category_id = 2 AND stock >= 20
'''
require = ["INSERT", "SELECT"]
verify = '''
SELECT order_id, product_id, quantity, unit_price FROM order_items ORDER BY order_id, product_id;
'''
hints = [
  "Write the SELECT first and run it: which products, and what goes in each new row?",
  "A SELECT can return constants as columns: `SELECT 30, id, 2, price FROM products WHERE …`.",
  "Then put `INSERT INTO order_items (order_id, product_id, quantity, unit_price)` in front of it.",
]
+++
Everything so far has read the shop. This chapter changes it, starting
with **INSERT**, which adds rows to a table:

```sql
INSERT INTO categories (id, name)
VALUES (6, 'Gift cards');

SELECT * FROM categories;
```

After the table's name come the columns you're giving values for, in
parentheses, then **VALUES** and the values in the same order: the first
value goes in the first column listed, and so on.

The column list is optional. `INSERT INTO categories VALUES (6, 'Gift
cards')` works too, but then you must give every column a value, in the
order the table defines them. That statement breaks the day someone adds a
column, or worse, puts values in the wrong ones. Name the columns.

> **Tip.** ▶ Try changes your copy of the shop for real. Run that example
> twice and the second run fails, because id 6 is taken by then.
> **⟲ Reset the shop** puts everything back. A check always runs on a
> fresh copy, so your experiments never count against you.

## Several rows at once

VALUES takes any number of rows, separated by commas:

```sql
INSERT INTO products (id, name, category_id, price, stock, discontinued)
VALUES
  (21, 'Kenya AA',   1, 17.50, 20, 0),
  (22, 'Peppermint', 2,  7.75, 30, 0);
```

It's one statement, so it's all or nothing. If one row is refused, none of
them go in.

## Columns you leave out

A column you don't list gets its **default**: the value the table's
definition gives it with `DEFAULT`, or NULL if it has none. In `products`,
`stock` and `discontinued` both default to 0:

```sql
INSERT INTO products (id, name, category_id, price)
VALUES (23, 'Sumatra Mandheling', 1, 16.50);

SELECT * FROM products WHERE id = 23;
```

> **Dialects.** Postgres and MySQL also take the word `DEFAULT` in place of
> a value: `VALUES (23, 'Sumatra Mandheling', 1, 16.50, DEFAULT, DEFAULT)`.
> SQLite doesn't, so there you leave the column out.

## Letting the database pick the id

Leave out the `id` and SQLite picks one. A column declared `INTEGER
PRIMARY KEY` is the row's own number (SQLite calls it the *rowid*), and a
new row gets one more than the largest in the table:

```sql
INSERT INTO categories (name) VALUES ('Gift sets');

SELECT id, name FROM categories;
```

On a fresh shop, Gift sets gets id 6. `SELECT last_insert_rowid()` tells
you which id your last INSERT got, and the lesson on RETURNING shows a
neater way.

If the newest row is deleted, its id can be handed out again. Declare the
column `INTEGER PRIMARY KEY AUTOINCREMENT` when an id must never come back.

> **Dialects.** Postgres declares a generated id as `id integer GENERATED
> ALWAYS AS IDENTITY` (or the older `serial`), MySQL as `id INT
> AUTO_INCREMENT PRIMARY KEY`. MySQL's `LAST_INSERT_ID()` does what
> `last_insert_rowid()` does.

## Inserting the result of a query

In place of VALUES, an INSERT can take a SELECT. Every row the query
returns becomes a new row, its columns lining up with the column list by
position. They can be constants, columns or expressions. Here order 31
(Benjamin's, still `placed`) gets one of every mug the shop still sells, at
the list price:

```sql
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
SELECT 31, id, 1, price
FROM products
WHERE category_id = 4 AND discontinued = 0;

SELECT * FROM order_items WHERE order_id = 31;
```

The query can be anything that returns the right number of columns: a
join, a GROUP BY, a CTE. Run the SELECT on its own first to see the rows
it would add. That habit pays off again in the next two lessons.

## When an INSERT is refused

A table's constraints are rules its rows must follow (the next chapter
shows how they're declared). A row that breaks one is refused, with an
error that names the rule:

```text
INSERT INTO categories (id) VALUES (6);
-- NOT NULL constraint failed: categories.name

INSERT INTO categories (id, name) VALUES (6, 'Tea');
-- UNIQUE constraint failed: categories.name

INSERT INTO categories (id, name) VALUES (2, 'Gifts');
-- UNIQUE constraint failed: categories.id

INSERT INTO products (id, name, category_id, price) VALUES (21, 'Free sample', 5, 0);
-- CHECK constraint failed: price > 0
```

A category must have a `name`. There is already one called Tea, and one
with id 2 (a primary key is unique too). And `products` has `CHECK (price >
0)`, so nothing is free.

### Foreign keys

`products.category_id` is declared `REFERENCES categories (id)`: a
product's category should exist. SQLite enforces that only when foreign
keys are switched on, for each connection, with `PRAGMA foreign_keys = ON`.
They're off by default, so old databases keep working, and they're off in
the shop. So this goes in without a complaint, though there's no category
99:

```sql
INSERT INTO products (id, name, category_id, price)
VALUES (24, 'Mystery item', 99, 5.00);
```

Run `PRAGMA foreign_keys = ON;` first, and the same INSERT fails with
`FOREIGN KEY constraint failed`. The setting lasts as long as the session
does; `PRAGMA foreign_keys = OFF;` turns it off again.

> **Dialects.** Postgres always enforces foreign keys, and so does MySQL
> with its usual InnoDB engine. An application on SQLite that wants them
> runs the PRAGMA each time it connects.
