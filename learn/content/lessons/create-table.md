+++
title = "Creating tables"
summary = "Define a table: its columns, their types, and the rules its rows must follow."

[[exercise]]
prompt = """
The shop is opening physical stores. Create a table `stores` with three
columns, in this order: `id` INTEGER PRIMARY KEY, `city` TEXT NOT NULL, and
`opened_on` TEXT (which may be NULL).
"""
solution = '''
CREATE TABLE stores (
  id        INTEGER PRIMARY KEY,
  city      TEXT NOT NULL,
  opened_on TEXT
)
'''
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('stores') ORDER BY cid;
'''
hints = [
  "`CREATE TABLE stores ( … )`, with one column per line: its name, its type, then its constraints.",
  "Separate the columns with commas, with none after the last one.",
]

[[exercise]]
prompt = """
Create a table `wishlist_items`, for products customers have saved for
later. Its columns, in order: `customer_id` INTEGER NOT NULL, referencing
`customers (id)`; `product_id` INTEGER NOT NULL, referencing `products
(id)`; and `added_on` TEXT NOT NULL. A customer can save a product only
once, so the pair (`customer_id`, `product_id`) is the primary key, in that
order.
"""
solution = '''
CREATE TABLE wishlist_items (
  customer_id INTEGER NOT NULL REFERENCES customers (id),
  product_id  INTEGER NOT NULL REFERENCES products (id),
  added_on    TEXT    NOT NULL,
  PRIMARY KEY (customer_id, product_id)
)
'''
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('wishlist_items') ORDER BY cid;
SELECT "from", lower("table"), lower(coalesce("to", 'id')) AS refers_to FROM pragma_foreign_key_list('wishlist_items') ORDER BY "from";
'''
hints = [
  "`REFERENCES customers (id)` goes after the column's type, as NOT NULL does.",
  "A primary key of two columns can't sit on either column. Write it after the columns, as a table constraint: `PRIMARY KEY (customer_id, product_id)`.",
]

[[exercise]]
prompt = """
Create a table `coupons` with these columns, in order: `id` INTEGER PRIMARY
KEY; `code` TEXT, NOT NULL and UNIQUE; `percent_off` INTEGER NOT NULL, with
a CHECK that it is between 1 and 100; and `active` INTEGER NOT NULL, with a
default of 1. Then try your rules out with the two statements the editor
starts with: an `INSERT OR IGNORE`, which skips any row a constraint
refuses, and a SELECT that shows which coupons went in. ✓ Check also tries
coupons of 0, 1, 100 and 101 percent.
"""
starter = '''
-- your CREATE TABLE coupons goes here, above the INSERT

INSERT OR IGNORE INTO coupons (id, code, percent_off) VALUES
  (1, 'WELCOME10', 10),
  (2, 'HALFOFF', 50),
  (3, 'TOOMUCH', 150),
  (4, 'WELCOME10', 15);

SELECT id, code, percent_off, active FROM coupons;
'''
solution = '''
CREATE TABLE coupons (
  id          INTEGER PRIMARY KEY,
  code        TEXT    NOT NULL UNIQUE,
  percent_off INTEGER NOT NULL CHECK (percent_off BETWEEN 1 AND 100),
  active      INTEGER NOT NULL DEFAULT 1
);

INSERT OR IGNORE INTO coupons (id, code, percent_off) VALUES
  (1, 'WELCOME10', 10),
  (2, 'HALFOFF', 50),
  (3, 'TOOMUCH', 150),
  (4, 'WELCOME10', 15);

SELECT id, code, percent_off, active FROM coupons
'''
require = ["CREATE TABLE"]
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('coupons') ORDER BY cid;
SELECT id, code, percent_off, active FROM coupons ORDER BY id;
INSERT OR IGNORE INTO coupons (id, code, percent_off)
VALUES (11, 'P0', 0), (12, 'P1', 1), (13, 'P100', 100), (14, 'P101', 101)
RETURNING code, percent_off;
'''
hints = [
  "Constraints follow the type, as many as the column needs: `code TEXT NOT NULL UNIQUE`.",
  "`CHECK (percent_off BETWEEN 1 AND 100)` and `DEFAULT 1` go after their column's type too.",
  "Two coupons should go in, WELCOME10 and HALFOFF, both active. TOOMUCH breaks the CHECK, and the second WELCOME10 breaks UNIQUE.",
]

[[exercise]]
prompt = """
Create a STRICT table `category_stats` with the columns `category_id`
INTEGER PRIMARY KEY, `product_count` INTEGER NOT NULL and `avg_price` REAL
NOT NULL. Fill it with one INSERT … SELECT: a row for each category that
has products, with its id, how many products it has, and their average
`price` rounded to 2 decimal places. Finish with `SELECT * FROM
category_stats` to see what went in.
"""
solution = '''
CREATE TABLE category_stats (
  category_id   INTEGER PRIMARY KEY,
  product_count INTEGER NOT NULL,
  avg_price     REAL    NOT NULL
) STRICT;

INSERT INTO category_stats (category_id, product_count, avg_price)
SELECT category_id, COUNT(*), ROUND(AVG(price), 2)
FROM products
GROUP BY category_id;

SELECT * FROM category_stats
'''
require = ["CREATE TABLE", "STRICT"]
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('category_stats') ORDER BY cid;
SELECT strict FROM pragma_table_list WHERE name = 'category_stats';
SELECT category_id, product_count, avg_price FROM category_stats ORDER BY category_id;
'''
hints = [
  "STRICT goes after the closing parenthesis: `CREATE TABLE category_stats ( … ) STRICT;`.",
  "Write the SELECT on its own first: `products` grouped by `category_id`, with COUNT and ROUND(AVG(…), 2).",
  "Then put `INSERT INTO category_stats (category_id, product_count, avg_price)` in front of it.",
]
+++
So far every table was already there. **CREATE TABLE** makes a new one:
its name, then its columns in parentheses, each with a type and any rules
(*constraints*) its values must follow.

```sql
CREATE TABLE suppliers (
  id      INTEGER PRIMARY KEY,
  name    TEXT NOT NULL UNIQUE,
  country TEXT NOT NULL,
  email   TEXT
);

INSERT INTO suppliers (id, name, country)
VALUES (1, 'Highland Roasters', 'Kenya');

SELECT * FROM suppliers;
```

The columns are separated by commas, and the table gets them in the order
you write them. Creating a table whose name is taken fails; `CREATE TABLE
IF NOT EXISTS suppliers (…)` quietly does nothing instead, which suits a
script that may run twice.

## Types, and SQLite's type affinity

The shop's columns are INTEGER, REAL (a floating-point number), TEXT and
BLOB (bytes, stored as given). There's no date type: dates are TEXT in
ISO-8601 (`2026-06-20`), which sorts correctly and which the date
functions read. Nor is there a BOOLEAN: `products.discontinued` holds 0 or
1 in an INTEGER.

In an ordinary SQLite table, a column's type is a preference, not a rule.
SQLite calls it the column's **type affinity**: a value is converted to the
column's type when that can be done without losing anything, and is
otherwise stored as it is.

```sql
CREATE TABLE loose (n INTEGER);

INSERT INTO loose (n) VALUES (1), ('2'), ('three'), (4.5);

SELECT n, typeof(n) FROM loose;
```

`'2'` became the integer 2, but `'three'` stayed text and `4.5` stayed a
real, all in an INTEGER column. SQLite accepts any type name, and works
out the affinity from it: `VARCHAR(50)` gets TEXT (the 50 is ignored), and
a name it doesn't recognise, such as `DATE`, gets NUMERIC.

### STRICT tables

Write **STRICT** after the closing parenthesis, and SQLite checks types
the way other databases do. A value that can't be converted without loss
is refused:

```text
CREATE TABLE tight (n INTEGER) STRICT;

INSERT INTO tight (n) VALUES ('three');
-- cannot store TEXT value in INTEGER column tight.n
```

A STRICT table's columns must each be INTEGER (or INT), REAL, TEXT, BLOB
or ANY, which takes anything. STRICT tables arrived in SQLite 3.37.

> **Dialects.** Postgres and MySQL always enforce types, and have many
> more of them: `VARCHAR(n)`, `NUMERIC(10, 2)` for exact money, `BOOLEAN`,
> `DATE`, `TIMESTAMP`. An ordinary SQLite table accepts those names, so
> most CREATE TABLEs written for Postgres or MySQL run in SQLite too.

## Constraints

Constraints are rules the database checks on every INSERT and UPDATE.
They're what refused the bad rows in the INSERT lesson.

| constraint | means |
|---|---|
| `PRIMARY KEY` | the column identifies the row: no two rows share a value |
| `NOT NULL` | the column must have a value |
| `UNIQUE` | no two rows have the same value (NULLs don't count) |
| `CHECK (condition)` | the condition must not be false for any row |
| `DEFAULT value` | the value an INSERT that leaves the column out gets |
| `REFERENCES t (col)` | each value must exist in `t.col`: a foreign key |

A CHECK passes when its condition is true *or NULL*, so `CHECK (price >
0)` lets a NULL price through, unless the column is NOT NULL as well.
Likewise, in SQLite only an INTEGER PRIMARY KEY (or any key in a STRICT
table) rules out NULL by itself: give any other primary key NOT NULL too.
And remember that SQLite checks REFERENCES only with `PRAGMA foreign_keys
= ON`.

Here they are together:

```sql
CREATE TABLE deliveries (
  id          INTEGER PRIMARY KEY,
  product_id  INTEGER NOT NULL REFERENCES products (id),
  quantity    INTEGER NOT NULL CHECK (quantity > 0),
  status      TEXT    NOT NULL DEFAULT 'expected'
                      CHECK (status IN ('expected', 'received')),
  received_on TEXT,
  CHECK (status = 'expected' OR received_on IS NOT NULL)
);

INSERT INTO deliveries (id, product_id, quantity) VALUES (1, 5, 30);

SELECT * FROM deliveries;
```

The last line of the definition is a **table constraint**: written after
the columns, it can involve several of them. A primary key or UNIQUE over
two columns is written that way too. `order_items` has `PRIMARY KEY
(order_id, product_id)`, so an order lists each product once.

## Looking at a table's definition

The sidebar lists each table's columns. In SQL, `pragma_table_info`
describes them, one row per column (`"notnull"` is in double quotes
because NOTNULL is also a keyword):

```sql
SELECT name, type, "notnull", dflt_value, pk
FROM pragma_table_info('products');
```

and `sqlite_schema` keeps the CREATE statement each table was made with:

```sql
SELECT name, sql FROM sqlite_schema WHERE type = 'table';
```

> **Tip.** `CREATE TABLE … AS SELECT …` makes a table from a query's
> result, rows and all: `CREATE TABLE teas AS SELECT * FROM products WHERE
> category_id = 2`. It copies the column names and, roughly, their types,
> but no constraints, not even the primary key.
