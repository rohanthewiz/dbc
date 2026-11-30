+++
title = "LIMIT, OFFSET and DISTINCT"
summary = "Take the first few rows, page through the rest, and drop duplicate rows."

[[exercise]]
prompt = """
Show the `name` and `price` of the five most expensive products, the most
expensive first.
"""
solution = "SELECT name, price FROM products ORDER BY price DESC LIMIT 5"
ordered = true
hints = [
  "Sort first, then keep the top of the list.",
  "`ORDER BY price DESC LIMIT 5`",
]

[[exercise]]
prompt = "List the countries the shop has customers in, each `country` once."
solution = "SELECT DISTINCT country FROM customers"
hints = [
  "`SELECT country FROM customers` has a row per customer, so USA appears six times.",
  "`SELECT DISTINCT country FROM customers`",
]

[[exercise]]
prompt = """
List each different pair of `department` and `title` among the employees,
once each. (The shop has two Roasters and two Packers.)
"""
solution = "SELECT DISTINCT department, title FROM employees"
hints = [
  "DISTINCT applies to the whole row: here, the pair of columns.",
  "`SELECT DISTINCT department, title FROM employees`",
]

[[exercise]]
prompt = """
The online catalogue lists the products still for sale (not discontinued),
six to a page, in `name` order from A to Z. Show page 2: the `id` and
`name` of the 7th to the 12th of those products, in that order.
"""
solution = "SELECT id, name FROM products WHERE discontinued = 0 ORDER BY name LIMIT 6 OFFSET 6"
ordered = true
hints = [
  "Page 2 skips the six products of page 1, then takes the next six.",
  "Filter with WHERE, sort with ORDER BY, then `LIMIT 6 OFFSET 6`.",
  "`WHERE discontinued = 0 ORDER BY name LIMIT 6 OFFSET 6`",
]
+++
## LIMIT

**LIMIT n** keeps the first `n` rows of a result and drops the rest:

```sql
SELECT name, price
FROM products
ORDER BY price DESC
LIMIT 3;
```

Those are the three most expensive products. A query like that is a
**top-N**: sort by whatever *top* means, then cut. The ORDER BY is what
gives LIMIT its meaning. Without one, `LIMIT 3` returns some three rows,
whichever the database happened to read first, and they may not be the
same three next time:

```sql
SELECT name, price FROM products LIMIT 3;
```

Ties at the cut are the same problem in small. If the 3rd and 4th rows tie
on the sort keys, chance decides which one makes the top three. Add a
tie-breaker to the ORDER BY to make it exact.

## OFFSET and paging

**OFFSET m** skips `m` rows before LIMIT starts counting. Together they
show a result one page at a time:

```sql
SELECT id, name FROM products ORDER BY name LIMIT 5 OFFSET 0;
SELECT id, name FROM products ORDER BY name LIMIT 5 OFFSET 5;
SELECT id, name FROM products ORDER BY name LIMIT 5 OFFSET 10;
```

Those are pages 1, 2 and 3, five to a page. Page `p`, counting from 1,
with `s` rows to a page, is `LIMIT s OFFSET (p - 1) * s`. Paging needs an
order with no ties. If two rows tie, each page's query can place them
differently, and a row can turn up on two pages, or on none.

> **Tip.** OFFSET still reads every row it skips, so page 1,000 of a big
> table is slow. For deep paging, remember the last row of the page you
> showed and ask for what comes after it. Page 2 above is
> `WHERE name > 'Cold Brew Kit' ORDER BY name LIMIT 5`.

SQLite, like MySQL, also accepts `LIMIT 5, 10`, which means OFFSET 5,
LIMIT 10: the numbers come the other way round from how they read.
`LIMIT … OFFSET …` says what it means.

> **Dialects.** LIMIT isn't in the SQL standard, though SQLite, Postgres
> and MySQL all have it. The standard spelling, which Postgres accepts too,
> is `FETCH FIRST 3 ROWS ONLY`, with `OFFSET 5 ROWS` before it to skip.
> SQL Server has `SELECT TOP 3 …`. SQLite takes neither.

```pgsql
SELECT name, price
FROM products
ORDER BY price DESC
FETCH FIRST 3 ROWS ONLY;
```

## DISTINCT

**SELECT DISTINCT** removes duplicate rows from the result:

```sql
SELECT DISTINCT country FROM customers;
```

Seven countries, each once, out of sixteen customers. DISTINCT works on
the whole row, not just the first column. With several columns, it keeps
each different combination once:

```sql
SELECT DISTINCT country, city FROM customers;
```

USA appears three times there (with Seattle, with Portland, and with no
city), because each of those pairs is different.

DISTINCT treats NULLs as the same value, so `SELECT DISTINCT city` gives
one NULL row for the two customers without a city, even though
`NULL = NULL` isn't true:

```sql
SELECT DISTINCT city FROM customers;
```

> **Tip.** When you reach for DISTINCT to get rid of duplicates you didn't
> expect, first ask where they came from. Often the query itself is wrong
> (a join that matches too many rows, as chapter 5 will show), and
> DISTINCT only hides it.

> **Dialects.** Postgres also has `DISTINCT ON (col)`, which keeps one row
> per value of `col`, the first one by the ORDER BY. SQLite and MySQL
> don't.

## The order so far

DISTINCT goes straight after SELECT. LIMIT and OFFSET come last, after
ORDER BY, and cut the sorted result:

```sql
SELECT DISTINCT country
FROM customers
WHERE joined_on >= '2025-01-01'
ORDER BY country
LIMIT 3;
```
