+++
title = "Upserts and RETURNING"
summary = "Insert a row or update the one already there, and get back the rows a change touched."

[[exercise]]
prompt = """
A stock count of Espresso Roast has come in as a whole product row: `id` 5,
`name` `Espresso Roast`, `category_id` 1, `price` 15.25, `stock` 24. Write
it as an INSERT that, since product 5 already exists, sets the existing
row's `stock` to the new row's instead. Use ON CONFLICT.
"""
solution = '''
INSERT INTO products (id, name, category_id, price, stock)
VALUES (5, 'Espresso Roast', 1, 15.25, 24)
ON CONFLICT (id) DO UPDATE SET stock = excluded.stock
'''
require = ["ON CONFLICT"]
verify = '''
SELECT id, name, category_id, price, stock, discontinued FROM products ORDER BY id;
'''
hints = [
  "After the VALUES, `ON CONFLICT (id)` says what to do when the id is taken.",
  "`DO UPDATE SET stock = excluded.stock`: `excluded` is the row that couldn't go in.",
]

[[exercise]]
prompt = """
Add two categories in one INSERT: `id` 6 named `Gift cards`, and `id` 7
named `Tea`. There's already a category called Tea, and `name` is UNIQUE,
so that row must be skipped while Gift cards still goes in.
"""
solution = '''
INSERT INTO categories (id, name)
VALUES (6, 'Gift cards'), (7, 'Tea')
ON CONFLICT DO NOTHING
'''
verify = '''
SELECT id, name FROM categories ORDER BY id;
'''
hints = [
  "A plain INSERT fails as a whole: the Tea row stops Gift cards going in too.",
  "`ON CONFLICT DO NOTHING` (or SQLite's `INSERT OR IGNORE`) skips just the row that conflicts.",
]

[[exercise]]
prompt = """
A delivery has arrived: 10 more Earl Grey (`id` 6, `name` `Earl Grey`,
`category_id` 2, `price` 8.50), and 12 of a new coffee, Kenya AA (`id` 21,
`category_id` 1, `price` 17.50). Write one INSERT of both rows, with the
delivered amounts as their `stock`, that adds the delivered amount to the
stock of a product that's already there, and inserts a product that isn't.
Use ON CONFLICT.
"""
solution = '''
INSERT INTO products (id, name, category_id, price, stock)
VALUES
  (6, 'Earl Grey', 2, 8.50, 10),
  (21, 'Kenya AA', 1, 17.50, 12)
ON CONFLICT (id) DO UPDATE SET stock = stock + excluded.stock
'''
require = ["ON CONFLICT"]
verify = '''
SELECT id, name, category_id, price, stock, discontinued FROM products ORDER BY id;
'''
hints = [
  "`ON CONFLICT (id) DO UPDATE` runs only for the rows whose id is taken. The others are inserted as usual.",
  "In DO UPDATE, a bare column is the existing row's value, and `excluded.stock` is the delivered amount.",
  "`SET stock = stock + excluded.stock`",
]

[[exercise]]
prompt = """
Snacks (`category_id` 5) are going up by 0.50 each. Raise their `price` by
0.50 with an UPDATE that returns each changed product's `id`, `name` and
new `price`, using RETURNING.
"""
solution = '''
UPDATE products
SET price = price + 0.50
WHERE category_id = 5
RETURNING id, name, price
'''
require = ["RETURNING"]
hints = [
  "Write the UPDATE first, then add a RETURNING clause at its end.",
  "`RETURNING id, name, price` lists the columns to give back, as a SELECT list does.",
]
+++
This lesson covers two things a change often needs: putting a row in
whether or not it's already there, and seeing what the change did without
a second query.

## Insert, or update if it's there

A plain INSERT of a row whose key is taken fails. Often what you mean is
"add this product, or if it's already there, update it". That's an
**upsert**, and SQLite writes it with **ON CONFLICT**:

```sql
INSERT INTO products (id, name, category_id, price, stock)
VALUES (1, 'House Blend', 1, 12.50, 55)
ON CONFLICT (id) DO UPDATE SET stock = excluded.stock;

SELECT * FROM products WHERE id = 1;
```

`ON CONFLICT (id)` names the column whose uniqueness the row might break,
the *conflict target*. It must be a primary key, a UNIQUE column or one
with a unique index. When product 1 already exists, the INSERT turns into
the UPDATE after `DO UPDATE`. In that UPDATE, a bare column means the row
already in the table, and **excluded** is the row that would have been
inserted. So `SET stock = excluded.stock` takes the new stock, and `SET
stock = stock + excluded.stock` would add it to the old one.

With several rows in the VALUES, each row is dealt with on its own: those
that conflict are updated, the rest are inserted.

## Or do nothing

`DO NOTHING` skips a row that conflicts, quietly. There's already a
category called Tea, so this inserts nothing, and doesn't fail either:

```sql
INSERT INTO categories (name) VALUES ('Tea')
ON CONFLICT (name) DO NOTHING;
```

Leave out the conflict target (`ON CONFLICT DO NOTHING`) and it skips a
row that breaks any uniqueness rule.

## SQLite's shortcuts: OR IGNORE and OR REPLACE

SQLite has an older way to say what an INSERT does on a conflict, written
between INSERT and INTO:

```sql
INSERT OR IGNORE INTO categories (name) VALUES ('Tea');
```

`INSERT OR IGNORE` is like ON CONFLICT DO NOTHING, and it also skips rows
that break a NOT NULL or CHECK rule.

`INSERT OR REPLACE` looks like an upsert, but isn't one. When a row
conflicts, it **deletes** the old row, then inserts the new one. Any column
the INSERT doesn't give gets its default, not its old value:

```sql
INSERT OR REPLACE INTO products (id, name, category_id, price)
VALUES (1, 'House Blend', 1, 13.00);

SELECT * FROM products WHERE id = 1;
```

House Blend's price is 13.00 now, and its stock is 0: the old row, stock
and all, is gone. Because it's a real delete, delete triggers fire,
and with foreign keys on, `ON DELETE CASCADE` takes the row's children with
it. To change some columns and keep the rest, use ON CONFLICT DO UPDATE.

> **Dialects.** Postgres has the same ON CONFLICT (SQLite borrowed it),
> but no OR IGNORE or OR REPLACE. MySQL writes an upsert as `INSERT …
> ON DUPLICATE KEY UPDATE stock = VALUES(stock)`, or from 8.0.19 on as
> `INSERT … AS new ON DUPLICATE KEY UPDATE stock = new.stock`. It takes no
> conflict target: any unique key counts. MySQL also has `INSERT IGNORE`,
> and `REPLACE INTO`, which deletes and then inserts, just as SQLite's does.

## RETURNING: see what changed

**RETURNING**, at the end of an INSERT, UPDATE or DELETE, makes it return
rows the way a SELECT does: one for each row it touched, with the columns
you list. Its commonest use is reading back the id the database picked:

```sql
INSERT INTO categories (name)
VALUES ('Gift boxes')
RETURNING id, name;
```

On an UPDATE, it returns the new values. Here every sold-out product gets
10 more in stock, and the UPDATE says which ones they were:

```sql
UPDATE products
SET stock = stock + 10
WHERE stock = 0
RETURNING id, name, stock;
```

On a DELETE, it returns the rows as they were before they went, which
makes a handy record of what you removed:

```sql
DELETE FROM reviews
WHERE rating <= 2
RETURNING *;
```

RETURNING takes expressions and aliases, as a SELECT list does
(`RETURNING id, price * stock AS stock_value`), but no aggregates. In dbc
its rows land in the grid like any query's.

> **Dialects.** SQLite has RETURNING from 3.35 on. Postgres has it on all
> three statements, and from version 18 `old.` and `new.` show both sides
> of an UPDATE. MySQL has none: you run a SELECT afterwards, and
> `LAST_INSERT_ID()` for a new id. MariaDB has it on INSERT and DELETE.
