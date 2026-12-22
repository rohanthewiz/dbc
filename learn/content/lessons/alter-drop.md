+++
title = "Changing and dropping tables"
summary = "Add, rename and drop columns, rename tables, and drop a table when it's done with."

[[exercise]]
prompt = "Add a column `phone`, of type TEXT, to the `customers` table."
solution = "ALTER TABLE customers ADD COLUMN phone TEXT"
verify = '''
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('customers') ORDER BY cid;
'''
hints = [
  "`ALTER TABLE customers ADD COLUMN …`, then the column as CREATE TABLE would have it.",
  "`ALTER TABLE customers ADD COLUMN phone TEXT`",
]

[[exercise]]
prompt = """
Add a column `featured` to `products`: INTEGER NOT NULL, with a default
of 0. Then feature the Burr Grinder (product 12) and the Gooseneck Kettle
(product 13) by setting their `featured` to 1.
"""
solution = '''
ALTER TABLE products ADD COLUMN featured INTEGER NOT NULL DEFAULT 0;

UPDATE products SET featured = 1 WHERE id IN (12, 13)
'''
verify = '''
SELECT name, upper(type), "notnull", dflt_value, pk FROM pragma_table_info('products') ORDER BY cid;
SELECT * FROM products ORDER BY id;
'''
hints = [
  "A NOT NULL column added to a table that has rows needs a DEFAULT: `ADD COLUMN featured INTEGER NOT NULL DEFAULT 0`.",
  "Then an UPDATE, with `WHERE id IN (12, 13)`.",
]

[[exercise]]
prompt = """
Rename the `reviews` table to `product_reviews`, rename its `reviewed_on`
column to `posted_on`, and drop its `comment` column.
"""
solution = '''
ALTER TABLE reviews RENAME TO product_reviews;

ALTER TABLE product_reviews RENAME COLUMN reviewed_on TO posted_on;

ALTER TABLE product_reviews DROP COLUMN comment
'''
verify = '''
SELECT name FROM sqlite_schema WHERE type = 'table' ORDER BY name;
SELECT name, upper(type), "notnull", pk FROM pragma_table_info('product_reviews') ORDER BY cid;
SELECT id, product_id, customer_id, rating, posted_on FROM product_reviews ORDER BY id;
'''
hints = [
  "Three ALTER TABLE statements, one change each.",
  "Once it's renamed, the table is `product_reviews`: the next two statements use that name.",
]

[[exercise]]
prompt = """
The shop will sell beans loose, by weight, so `products.stock` needs to hold
fractions: change its type from INTEGER to REAL. SQLite can't change a
column's type in place, so rebuild the table. Keep every other column and
constraint, every row, and the name `products`, as they are. (`SELECT sql
FROM sqlite_schema WHERE name = 'products'` shows the table's definition.)
"""
solution = '''
CREATE TABLE products_new (
  id           INTEGER PRIMARY KEY,
  name         TEXT    NOT NULL,
  category_id  INTEGER NOT NULL REFERENCES categories (id),
  price        REAL    NOT NULL CHECK (price > 0),
  stock        REAL    NOT NULL DEFAULT 0,
  discontinued INTEGER NOT NULL DEFAULT 0
);

INSERT INTO products_new (id, name, category_id, price, stock, discontinued)
SELECT id, name, category_id, price, stock, discontinued FROM products;

DROP TABLE products;

ALTER TABLE products_new RENAME TO products
'''
verify = '''
SELECT name, upper(type), "notnull", dflt_value, pk FROM pragma_table_info('products') ORDER BY cid;
SELECT id, name, category_id, price, stock, typeof(stock), discontinued FROM products ORDER BY id;
SELECT "from", lower("table"), lower(coalesce("to", 'id')) AS refers_to FROM pragma_foreign_key_list('products') ORDER BY "from";
SELECT lower(sql) LIKE '%check%' AS has_check FROM sqlite_schema WHERE name = 'products';
SELECT "from", lower("table"), lower(coalesce("to", 'id')) AS refers_to FROM pragma_foreign_key_list('order_items') ORDER BY "from";
SELECT name FROM sqlite_schema WHERE type = 'table' ORDER BY name;
'''
hints = [
  "Copy the CREATE TABLE that `sqlite_schema` shows, call the new table `products_new`, and make `stock` REAL.",
  "Copy the rows across with `INSERT INTO products_new (…) SELECT … FROM products`, then drop `products`.",
  "Last, `ALTER TABLE products_new RENAME TO products`. (Don't rename the old table out of the way first: `order_items` would follow it.)",
]
+++
A table's definition can change after it's made. **ALTER TABLE** changes
it in place, and **DROP TABLE** removes it.

> **Tip.** The examples here change the shop's tables for real, and some
> can run only once: a column can't be added twice, or a table dropped
> twice. **⟲ Reset the shop** puts everything back as it was.

## Adding a column

```sql
ALTER TABLE customers ADD COLUMN phone TEXT;

SELECT id, first_name, phone FROM customers;
```

The new column goes at the end, and every row already there gets NULL in
it, or the column's DEFAULT if it has one. That's why a NOT NULL column
needs a DEFAULT: the rows already there need some value.

```sql
ALTER TABLE products ADD COLUMN on_sale INTEGER NOT NULL DEFAULT 0;

SELECT id, name, on_sale FROM products;
```

Without `DEFAULT 0`, SQLite refuses with `Cannot add a NOT NULL column
with default value NULL`. It can't add a PRIMARY KEY or UNIQUE column
either. (A unique index, two lessons on, adds uniqueness to a column
that's already there.)

## Renaming

```sql
ALTER TABLE customers RENAME COLUMN joined_on TO signed_up_on;

ALTER TABLE categories RENAME TO product_categories;

SELECT * FROM product_categories;
```

SQLite updates what refers to a renamed table or column inside the
database: indexes, views, triggers and other tables' REFERENCES. After
that rename, `products.category_id` says `REFERENCES "product_categories"
(id)`, as `SELECT sql FROM sqlite_schema WHERE name = 'products'` shows.
Queries saved anywhere else, in scripts or in an application, still use
the old name, so rename with care.

## Dropping a column

```sql
ALTER TABLE customers DROP COLUMN city;

SELECT * FROM customers;
```

The column and everything in it are gone. SQLite (3.35 and later) refuses
to drop a column that is the primary key, is UNIQUE, has an index, or is
used by a view, a trigger or another column's CHECK. Deal with those
first.

## Dropping a table

```sql
DROP TABLE reviews;
```

The table, its rows and its indexes are gone, with no undo (unless you're
inside a transaction, which a later chapter covers). `DROP TABLE reviews`
fails if there's no such table; `DROP TABLE IF EXISTS reviews` doesn't.

## What SQLite can't alter

SQLite's ALTER TABLE does the four things above, and nothing more. It
can't change a column's type, add or remove a constraint (NOT NULL, CHECK,
a foreign key) or change a column's default. For those you rebuild the
table: create the new shape under a temporary name, copy the rows across,
drop the old table, and give the new one its name. Here `employees.salary`
becomes REAL, with a CHECK that it's above zero:

```sql
CREATE TABLE employees_new (
  id         INTEGER PRIMARY KEY,
  name       TEXT    NOT NULL,
  title      TEXT    NOT NULL,
  department TEXT    NOT NULL,
  manager_id INTEGER REFERENCES employees (id),
  hired_on   TEXT    NOT NULL,
  salary     REAL    NOT NULL CHECK (salary > 0)
);

INSERT INTO employees_new (id, name, title, department, manager_id, hired_on, salary)
SELECT id, name, title, department, manager_id, hired_on, salary
FROM employees;

DROP TABLE employees;

ALTER TABLE employees_new RENAME TO employees;

SELECT name, type FROM pragma_table_info('employees');
```

`SELECT sql FROM sqlite_schema WHERE name = 'employees'` gives you the old
definition to start from. A few cautions:

- Do the four steps in one transaction (the Transactions chapter shows
  how), so that a failure halfway leaves the old table as it was.
- Give the *new* table the temporary name, never the old one. Rename
  `employees` to `employees_old` first, and SQLite helpfully updates every
  REFERENCES to say `employees_old`, which you are about to drop.
- If foreign keys are on, turn them off for the rebuild. Dropping the old
  table would otherwise trip every reference to it.
- Indexes and triggers on the old table go with it. Create them again
  afterwards.

> **Dialects.** Postgres and MySQL change a column in place. Postgres:
> `ALTER TABLE employees ALTER COLUMN salary TYPE numeric(10, 2)`, `ALTER
> COLUMN salary SET NOT NULL`, `ADD CONSTRAINT salary_positive CHECK
> (salary > 0)`. MySQL: `ALTER TABLE employees MODIFY COLUMN salary
> DECIMAL(10, 2) NOT NULL`, where MODIFY restates the whole column. MySQL
> also commits any open transaction before DDL, so its CREATE, ALTER and
> DROP can't be rolled back; Postgres' and SQLite's can.
