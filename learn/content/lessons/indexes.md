+++
title = "Indexes"
summary = "Make lookups fast with an index, and read a query plan to see whether one is used."

[[exercise]]
prompt = """
Create an index named `customers_country` on the `country` column of
`customers`.
"""
solution = "CREATE INDEX customers_country ON customers (country)"
verify = '''
SELECT name, "unique" FROM pragma_index_list('customers') ORDER BY name;
SELECT seqno, name FROM pragma_index_info('customers_country') ORDER BY seqno;
'''
hints = [
  "The statement names the index, then the table, then the column in parentheses: `CREATE INDEX name ON table (column)`.",
  "`CREATE INDEX customers_country ON customers (country)`",
]

[[exercise]]
prompt = """
No two products should share a name. `products` has no UNIQUE constraint
on `name`, and SQLite's ALTER TABLE can't add one, but a unique index does
the same job. Create one named `products_name` on the `name` column of
`products`.
"""
solution = "CREATE UNIQUE INDEX products_name ON products (name)"
verify = '''
SELECT name, "unique" FROM pragma_index_list('products') ORDER BY name;
SELECT seqno, name FROM pragma_index_info('products_name') ORDER BY seqno;
'''
hints = [
  "`CREATE UNIQUE INDEX` is CREATE INDEX with UNIQUE added.",
  "`CREATE UNIQUE INDEX products_name ON products (name)`",
]

[[exercise]]
prompt = """
This query lists a customer's orders, oldest first:
`SELECT id, ordered_at FROM orders WHERE customer_id = 1 ORDER BY
ordered_at`. Create one index on `orders` (name it what you like), over
the two columns that let SQLite find that customer's orders without a scan
and return them already sorted, so it can skip the sort. Put them in the
order that makes that work.
"""
solution = "CREATE INDEX orders_customer_date ON orders (customer_id, ordered_at)"
verify = '''
SELECT ii.seqno, ii.name
FROM pragma_index_list('orders') AS il
JOIN pragma_index_info(il.name) AS ii
WHERE il.origin = 'c'
ORDER BY il.name, ii.seqno;
'''
hints = [
  "The WHERE tests `customer_id` with `=`, and the ORDER BY sorts on `ordered_at`.",
  "The column you look up by goes first. Within one customer, the index is then already in `ordered_at` order.",
  "`CREATE INDEX orders_customer_date ON orders (customer_id, ordered_at)`",
]
+++
Look something up in a book and you don't read every page: you turn to the
index at the back, where the terms are in sorted order, each with the pages
it's on. A database **index** is the same idea: a sorted copy of one or
more columns, each value with a pointer to its row.

Without one, `WHERE city = 'Seattle'` reads every row of `customers` and
tests each one: a **scan**. With an index on `city`, SQLite finds Seattle
in the sorted list in a few steps, and reads only those rows: a
**search**. With the shop's 16 customers you won't feel the difference.
With 16 million, it's seconds against microseconds.

## Is an index used? EXPLAIN QUERY PLAN

Put **EXPLAIN QUERY PLAN** in front of a query, and SQLite tells you how
it would run it, without running it:

```sql
EXPLAIN QUERY PLAN
SELECT * FROM customers WHERE city = 'Seattle';
```

On the shop as it is, that's a scan. Now create an index on `city`, and
ask again:

```sql
CREATE INDEX customers_city ON customers (city);

EXPLAIN QUERY PLAN
SELECT * FROM customers WHERE city = 'Seattle';
```

```text
without the index:  SCAN customers
with it:            SEARCH customers USING INDEX customers_city (city=?)
```

The wording varies a little between SQLite versions, but `SCAN` (read
every row) against `SEARCH … USING INDEX` (look the rows up) is the thing
to read.

**CREATE INDEX** takes a name for the index (`table_column` is a common
convention), the table, and the columns it sorts by. Once it exists, the
database keeps it up to date and uses it on its own: no query has to
mention it. `DROP INDEX customers_city` removes it again.

dbc draws plans for you. An EXPLAIN you run opens in the results pane's
Plan tab as a tree, with findings under it (the raw rows stay in the
grid). And you needn't type EXPLAIN at all: put the caret in a plain query
and press **◈ Explain** in the toolbar, or Ctrl+X. On the shop's small
tables the findings will say a scan is fine. On a big table they flag a
full scan an index could avoid, with the CREATE INDEX that would help and
an **⤓ Insert** button that puts it in the editor for you to run, or not.

## Keys come with indexes

You've been using indexes all along. An INTEGER PRIMARY KEY is the order
the table itself is stored in, so `WHERE id = 5` is always a search. A
UNIQUE constraint gets an index made for it automatically, which is how
the database checks for duplicates quickly: `customers.email` has one,
called `sqlite_autoindex_customers_1`. `pragma_index_list` lists a table's
indexes:

```sql
SELECT name, "unique", origin FROM pragma_index_list('customers');
```

## Unique indexes

`CREATE UNIQUE INDEX` makes an index that also refuses duplicates, just as
a UNIQUE constraint does. It's how you add uniqueness to a table that
already exists, which SQLite's ALTER TABLE can't do:

```sql
CREATE UNIQUE INDEX employees_name ON employees (name);
```

```text
INSERT INTO employees (id, name, title, department, hired_on, salary)
VALUES (12, 'Sam Rivera', 'Packer', 'Operations', '2026-06-01', 39500);
-- UNIQUE constraint failed: employees.name
```

If the rows already there break the rule, the CREATE itself fails, and you
fix the data first.

## Several columns, and their order

An index can cover several columns. It sorts by the first, then by the
second within each value of the first, and so on, like a phone book sorted
by last name, then first name:

```sql
CREATE INDEX reviews_product_date ON reviews (product_id, reviewed_on);

EXPLAIN QUERY PLAN
SELECT rating, comment FROM reviews
WHERE product_id = 2 AND reviewed_on >= '2025-06-01';
```

That index finds `WHERE product_id = 2`, and `WHERE product_id = 2 AND
reviewed_on >= '2025-06-01'`: within product 2, the dates are in order, so
the range is one stretch of the index. It also helps a sort: for `WHERE
product_id = 2 ORDER BY reviewed_on`, one product's entries already come
in date order, and the sort can be skipped. (A sort shows in the plan as
`USE TEMP B-TREE FOR ORDER BY`.) But it can't find `WHERE reviewed_on >=
'2025-06-01'` quickly on its own, any more than a phone book can find
everyone whose first name is Ava. So the order of the columns matters:
the ones tested with `=` first, then the one used for a range or a sort.

## Covering and partial indexes

If an index holds every column a query uses, SQLite answers from the index
alone and never goes to the table. The plan then says `COVERING INDEX`:

```sql
CREATE INDEX reviews_product_rating ON reviews (product_id, rating);

EXPLAIN QUERY PLAN
SELECT AVG(rating) FROM reviews WHERE product_id = 2;
```

An index with a WHERE of its own is a **partial index**. It holds only the
rows that pass, so it stays small, and a change to any other row costs it
nothing. That suits a question you ask all day about a few rows out of many,
such as which orders are waiting to be sent:

```sql
CREATE INDEX orders_waiting ON orders (ordered_at) WHERE status = 'placed';

EXPLAIN QUERY PLAN
SELECT id, ordered_at FROM orders WHERE status = 'placed' ORDER BY ordered_at;
```

The plan says `SCAN`, but of `orders_waiting`: two entries, already in date
order. Only a query whose own WHERE includes `status = 'placed'` can use it.

## When an index can't help

An index holds a column's values in sorted order, so it helps only when a
query asks about those values in a way the sorted order can answer:

- **A function on the column.** `WHERE lower(city) = 'seattle'` asks
  about `lower(city)`, which the index on `city` doesn't hold, so it's a
  scan. Test the bare column where you can: `WHERE price > 20 / 1.2`
  rather than `WHERE price * 1.2 > 20`. SQLite and Postgres can also index
  an expression itself: `CREATE INDEX customers_lower_city ON customers
  (lower(city))`.
- **A leading wildcard.** `WHERE last_name LIKE '%son'` could match
  anywhere in the sorted order, so every entry has to be read. In SQLite
  even `LIKE 'Sea%'` scans, because LIKE ignores case and the index
  doesn't; `GLOB 'Sea*'` (which is case-sensitive) or `city >= 'Sea' AND
  city < 'Seb'` can use it.
- **Most of the table.** When a condition keeps most of the rows (`WHERE
  discontinued = 0`), reading the table straight through is about as quick
  as looking each row up, and an index saves next to nothing.

## What an index costs

Indexes aren't free. Each one takes space, and every INSERT and DELETE,
and every UPDATE of an indexed column, has to update each of the table's
indexes as well. A table with ten indexes is slow to write to. So index
the columns your queries filter, join and sort on, not every column just
in case.

Foreign key columns, such as `orders.customer_id` and
`order_items.product_id`, are a good place to start: joins use them all
the time, and neither SQLite nor Postgres indexes them for you. (MySQL's
InnoDB does.)

> **Dialects.** Postgres and MySQL show a plan with `EXPLAIN SELECT …`,
> and `EXPLAIN ANALYZE` runs the query and reports real timings. Postgres
> can build an index without blocking writes (`CREATE INDEX
> CONCURRENTLY`), and has kinds beyond the sorted B-tree, such as GIN for
> full-text search and arrays. It has partial indexes too; MySQL doesn't.
