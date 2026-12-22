+++
title = "Sorting with ORDER BY"
summary = "Put rows in the order you want: up or down, by several keys, with the NULLs where you choose."

[[exercise]]
prompt = """
List every product's `name` and `price`, from the most expensive to the
cheapest. (No two products cost the same.)
"""
solution = "SELECT name, price FROM products ORDER BY price DESC"
ordered = true
hints = [
  "ORDER BY sorts from small to large unless you say otherwise.",
  "`ORDER BY price DESC`",
]

[[exercise]]
prompt = """
List the `category_id`, `name` and `price` of every product, sorted by
`category_id` from 1 up, and within each category from the most expensive
product to the cheapest.
"""
solution = "SELECT category_id, name, price FROM products ORDER BY category_id, price DESC"
ordered = true
hints = [
  "Two sort keys, separated by a comma: the second only orders the rows that tie on the first.",
  "Each key has its own direction, and DESC applies only to the key it follows.",
  "`ORDER BY category_id, price DESC`",
]

[[exercise]]
prompt = """
Show each product's `name` and the value of its stock (`price` times
`stock`) as `stock_value`, the largest value first. Products with the same
stock value come in `name` order, A to Z.
"""
solution = "SELECT name, price * stock AS stock_value FROM products ORDER BY stock_value DESC, name"
ordered = true
hints = [
  "You can sort by a column's alias: `ORDER BY stock_value DESC`.",
  "Two products are out of stock, so both are worth 0, and `name` has to break the tie.",
  "`ORDER BY stock_value DESC, name`",
]

[[exercise]]
prompt = """
List every order's `id`, `status` and `shipped_on`, by `shipped_on` from
the earliest to the latest. The orders that haven't shipped (no
`shipped_on`) go at the end, in `id` order.
"""
solution = "SELECT id, status, shipped_on FROM orders ORDER BY shipped_on NULLS LAST, id"
ordered = true
hints = [
  "SQLite puts NULLs first when it sorts upwards. You want them last.",
  "`NULLS LAST` goes right after the sort key it's about.",
  "`ORDER BY shipped_on NULLS LAST, id`: the `id` orders the unshipped ones among themselves.",
]
+++
A table has no order of its own. Without **ORDER BY**, rows come back in
whatever order suits the database: often the order they were added in,
but nothing promises it, and it can change when the data or the query
does. When the order matters, ask for it:

```sql
SELECT name, price
FROM products
ORDER BY price;
```

## Up or down

ORDER BY sorts **ascending** (small to large, A to Z, early to late)
unless you add **DESC** for descending. `ASC` says the default out loud.

```sql
SELECT first_name, last_name, joined_on
FROM customers
ORDER BY joined_on DESC;
```

Numbers sort as numbers and text alphabetically, by character code (so
capitals before lower case). ISO dates, being text that sorts, go from
earliest to latest.

Capitals first means that a product typed in as `decaf blend` would come
after `Travel Tumbler`, at the very end. To sort without regard to case, add
**COLLATE NOCASE** to the key:

```sql
SELECT name FROM products ORDER BY name COLLATE NOCASE;
```

It works in a comparison as well: `country = 'canada' COLLATE NOCASE` finds
Canada.

> **Dialects.** NOCASE is SQLite's. Postgres sorts by the database's locale,
> which usually puts `decaf` beside `Decaf` already, and MySQL's default
> collations ignore case. `ORDER BY lower(name)` does it in all three.

## Several keys

List several sort keys, separated by commas. The second key decides only
between rows that tie on the first, the third only between rows that tie
on both, and so on:

```sql
SELECT country, city, first_name, last_name
FROM customers
ORDER BY country, city, last_name;
```

Each key has its own direction. In `ORDER BY country, joined_on DESC`,
only `joined_on` is descending, and `country` still goes A to Z. Expecting
both to go down is a common slip. For that, write
`ORDER BY country DESC, joined_on DESC`.

```sql
SELECT country, first_name, joined_on
FROM customers
ORDER BY country, joined_on DESC;
```

## Ties

Rows that tie on every key come back in no particular order, and may come
back in another order next time. Whenever the order must be exact (a
report, a page of results, a test), end with a key that is unique, such as
`id` or `name`:

```sql
SELECT name, stock FROM products ORDER BY stock, name;
```

Espresso Roast and Espresso Cups both have a stock of 0. The `name` key
decides which comes first, every time.

## By an expression, an alias or a position

You can sort by anything you can compute, whether you select it or not:

```sql
SELECT name, price, stock
FROM products
ORDER BY price * stock DESC;
```

A column alias works too, because ORDER BY comes after SELECT has named
its columns:

```sql
SELECT name, price * stock AS stock_value
FROM products
ORDER BY stock_value DESC;
```

So does a column's position in the select list: `ORDER BY 2 DESC` sorts by
the second column. It's quick to type, but its meaning quietly changes
when someone adds a column to the SELECT, so prefer a name.

## Where the NULLs go

SQLite treats NULL as smaller than any value. NULLs come **first** in an
ascending sort and last in a descending one. **NULLS FIRST** and
**NULLS LAST** put them where you want them:

```sql
SELECT first_name, city
FROM customers
ORDER BY city NULLS LAST;
```

> **Dialects.** Postgres does the opposite by default: NULL is larger than
> any value, so NULLs come last going up and first going down. MySQL sorts
> them as SQLite does. Postgres and SQLite accept NULLS FIRST and NULLS
> LAST; MySQL doesn't, but sorting on `city IS NULL` first works in all
> three: `ORDER BY city IS NULL, city`.

## Where ORDER BY goes

ORDER BY comes after WHERE. It sorts the rows that WHERE kept:

```sql
SELECT name, price
FROM products
WHERE category_id = 2
ORDER BY price DESC;
```
