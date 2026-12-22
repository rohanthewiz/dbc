+++
title = "Designing tables: keys and normalization"
summary = "Decide what goes in which table, so that every fact is stored once."

[[exercise]]
prompt = """
The shop runs workshops, and somebody keeps the sign-ups in one wide table,
`signups_flat`, which the editor creates for you. A workshop is held in one
room, but the room is typed again on every sign-up. Find the workshops that
are down for more than one room: show the `workshop` and the number of
different rooms it has.
"""
starter = '''
CREATE TABLE signups_flat (workshop TEXT, room TEXT, customer_id INTEGER);

INSERT INTO signups_flat (workshop, room, customer_id) VALUES
  ('Latte art',    'Roastery',     1),
  ('Latte art',    'Roastery',     2),
  ('Latte art',    'Tasting room', 3),
  ('Home brewing', 'Tasting room', 1),
  ('Home brewing', 'Tasting room', 4),
  ('Tea tasting',  'Roastery',     7);

-- your query goes here
'''
solution = '''
CREATE TABLE signups_flat (workshop TEXT, room TEXT, customer_id INTEGER);

INSERT INTO signups_flat (workshop, room, customer_id) VALUES
  ('Latte art',    'Roastery',     1),
  ('Latte art',    'Roastery',     2),
  ('Latte art',    'Tasting room', 3),
  ('Home brewing', 'Tasting room', 1),
  ('Home brewing', 'Tasting room', 4),
  ('Tea tasting',  'Roastery',     7);

SELECT workshop, COUNT(DISTINCT room) AS rooms
FROM signups_flat
GROUP BY workshop
HAVING COUNT(DISTINCT room) > 1
'''
hints = [
  "One row per workshop means GROUP BY `workshop`.",
  "`COUNT(DISTINCT room)` counts the different rooms in each group, and HAVING can test it.",
  "`GROUP BY workshop HAVING COUNT(DISTINCT room) > 1`",
]

[[exercise]]
prompt = """
The rooms have been corrected. Now split `signups_flat`, which the editor
creates for you, so that a room is stored once. Create `workshops`, with
the columns `id` INTEGER PRIMARY KEY, `title` TEXT NOT NULL UNIQUE and
`room` TEXT NOT NULL. Create `signups`, with `workshop_id` INTEGER NOT NULL
referencing `workshops (id)` and `customer_id` INTEGER NOT NULL referencing
`customers (id)`, the two together being its primary key, in that order.
Then fill both from `signups_flat`. The workshops can have any ids you like.
"""
starter = '''
CREATE TABLE signups_flat (workshop TEXT, room TEXT, customer_id INTEGER);

INSERT INTO signups_flat (workshop, room, customer_id) VALUES
  ('Latte art',    'Roastery',     1),
  ('Latte art',    'Roastery',     2),
  ('Latte art',    'Roastery',     3),
  ('Home brewing', 'Tasting room', 1),
  ('Home brewing', 'Tasting room', 4),
  ('Tea tasting',  'Roastery',     7);

-- create workshops and signups, then fill them
'''
solution = '''
CREATE TABLE signups_flat (workshop TEXT, room TEXT, customer_id INTEGER);

INSERT INTO signups_flat (workshop, room, customer_id) VALUES
  ('Latte art',    'Roastery',     1),
  ('Latte art',    'Roastery',     2),
  ('Latte art',    'Roastery',     3),
  ('Home brewing', 'Tasting room', 1),
  ('Home brewing', 'Tasting room', 4),
  ('Tea tasting',  'Roastery',     7);

CREATE TABLE workshops (
  id    INTEGER PRIMARY KEY,
  title TEXT NOT NULL UNIQUE,
  room  TEXT NOT NULL
);

CREATE TABLE signups (
  workshop_id INTEGER NOT NULL REFERENCES workshops (id),
  customer_id INTEGER NOT NULL REFERENCES customers (id),
  PRIMARY KEY (workshop_id, customer_id)
);

INSERT INTO workshops (title, room)
SELECT DISTINCT workshop, room FROM signups_flat;

INSERT INTO signups (workshop_id, customer_id)
SELECT w.id, f.customer_id
FROM signups_flat f
JOIN workshops w ON w.title = f.workshop
'''
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('workshops') ORDER BY cid;
SELECT COUNT(*) AS unique_rules FROM pragma_index_list('workshops') WHERE "unique" = 1;
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('signups') ORDER BY cid;
SELECT "from", lower("table"), lower(coalesce("to", 'id')) AS refers_to FROM pragma_foreign_key_list('signups') ORDER BY "from";
SELECT title, room FROM workshops ORDER BY title;
SELECT w.title, s.customer_id FROM signups s JOIN workshops w ON w.id = s.workshop_id ORDER BY w.title, s.customer_id;
'''
hints = [
  "Fill `workshops` first, since the sign-ups need its ids. `SELECT DISTINCT workshop, room FROM signups_flat` is one row per workshop.",
  "Leave `id` out of that INSERT, and SQLite numbers the workshops for you.",
  "For `signups`, join the flat table to the new one on the title to find each id: `SELECT w.id, f.customer_id FROM signups_flat f JOIN workshops w ON w.title = f.workshop`.",
]

[[exercise]]
prompt = """
The shop wants to tag its products. A product can have many tags, and a tag
goes on many products. Create `tags`, with `id` INTEGER PRIMARY KEY and
`name` TEXT NOT NULL UNIQUE. Create `product_tags`, with `product_id`
INTEGER NOT NULL referencing `products (id)` and `tag_id` INTEGER NOT NULL
referencing `tags (id)`, and the pair as its primary key, in that order. Add
the tags `gift` (id 1) and `bestseller` (id 2). Then tag House Blend
(product 1) with both, and the Travel Tumbler (product 15) with `gift`.
"""
solution = '''
CREATE TABLE tags (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE product_tags (
  product_id INTEGER NOT NULL REFERENCES products (id),
  tag_id     INTEGER NOT NULL REFERENCES tags (id),
  PRIMARY KEY (product_id, tag_id)
);

INSERT INTO tags (id, name) VALUES (1, 'gift'), (2, 'bestseller');

INSERT INTO product_tags (product_id, tag_id) VALUES (1, 1), (1, 2), (15, 1)
'''
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('tags') ORDER BY cid;
SELECT COUNT(*) AS unique_rules FROM pragma_index_list('tags') WHERE "unique" = 1;
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('product_tags') ORDER BY cid;
SELECT "from", lower("table"), lower(coalesce("to", 'id')) AS refers_to FROM pragma_foreign_key_list('product_tags') ORDER BY "from";
SELECT id, name FROM tags ORDER BY id;
SELECT product_id, tag_id FROM product_tags ORDER BY product_id, tag_id;
'''
hints = [
  "`product_tags` has the shape of `order_items`: a row says that this product has this tag.",
  "The key of two columns is a line of its own: `PRIMARY KEY (product_id, tag_id)`.",
  "Three taggings, three rows: `INSERT INTO product_tags (product_id, tag_id) VALUES (1, 1), (1, 2), (15, 1)`.",
]
+++
You can create a table. The harder question is *which* tables, and which
columns go in which. The shop has seven rather than one big one, and this
lesson is about why. One rule does most of the work: **store each fact
once**.

## What goes wrong in one big table

Here are some orders with everything on each row, as you might keep them in
a spreadsheet:

```sql
CREATE TABLE orders_flat (
  order_id INTEGER, customer TEXT, city TEXT, product TEXT, quantity INTEGER
);

INSERT INTO orders_flat (order_id, customer, city, product, quantity) VALUES
  (1, 'Ava Thompson', 'Seattle',   'House Blend', 2),
  (1, 'Ava Thompson', 'Seattle',   'Classic Mug', 1),
  (2, 'Liam Chen',    'Vancouver', 'Earl Grey',   3),
  (4, 'Ava Thompson', 'Seattle',   'House Blend', 1);

UPDATE orders_flat SET city = 'Portland' WHERE order_id = 4;

SELECT DISTINCT customer, city FROM orders_flat;
```

Ava moved, the UPDATE reached one of her three rows, and now she lives in
two cities. Nothing in the table can say which is right. There are two more
problems of the same kind:

- **You can't add a fact on its own.** A customer who hasn't ordered yet has
  no row to be in.
- **You can lose a fact by accident.** Delete Liam's only order, and his
  city goes with it.

All three come from one cause: a customer's city is a fact about the
*customer*, kept in a table about *order lines*.

## One table per kind of thing

So give each kind of thing its own table, with a primary key, and put in it
only the columns that describe that thing. Everything else points at it by
its key. Splitting tables until this is so is called **normalization**. You
may meet its steps under their formal names, the first three *normal
forms*, which come down to three questions:

1. **Does each column hold one value?** Not a list like `'gift,sale'`. A
   list can't be joined, and finding one item in it takes a LIKE that also
   matches `'gift card'`.
2. **Does each column depend on the whole key?** In a table keyed by
   (`order_id`, `product_id`), the product's name depends on the product
   alone, so it belongs in `products`.
3. **Does it depend on the key, and not on another column?** A customer's
   city in `orders` depends on `customer_id`, so it belongs in `customers`.

## Relationships

How two kinds of things relate tells you where the foreign key goes.

- **One to many.** A category has many products, and a product has one
  category. The key goes on the *many* side: `products.category_id`.
- **Many to many.** An order has many products, and a product is on many
  orders. Neither table can hold the other's key, since it would need a
  list. Put a third table between them, a **junction table**, with one row
  per pair: `order_items`.
- **One to one.** Usually these are just columns of the same table.

A junction table's primary key is most often the pair of foreign keys, so
the same pair can't go in twice. It can have columns of its own as well.
`quantity` is about neither the order nor the product, but about that
product *on that order*:

```sql
SELECT order_id, product_id, quantity, unit_price
FROM order_items
WHERE order_id = 1;
```

## Choosing a key

A primary key should be unique, never empty, and **never change**, since
other tables hold copies of it. An email address looks like a good key for a
customer until somebody changes theirs. That's why most tables use a number
with no meaning, such as `id`. If something else must be unique as well, say
so with UNIQUE, as `customers.email` does.

> **Tip.** To see the shop's tables with their keys drawn between them, make
> the Learn SQL tab active and press **ERD** in the sidebar, above the list
> of tables.

## Repeating on purpose

`order_items.unit_price` looks like a copy of `products.price`. It isn't:
one is what the product costs *now*, the other what the customer paid
*then*. When the price goes up, past orders mustn't change. Two columns that
can rightly differ are two facts.

An order's total is another matter. It can always be worked out from its
lines, so storing it adds a second copy that can go wrong. Compute it, in a
view if you need it often. Large systems do sometimes store totals to save
time (called *denormalizing*). Do that when you have measured a need, not
from the start, and decide what keeps the copy right. A trigger, a few
lessons on, is one way.
