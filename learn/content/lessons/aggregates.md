+++
title = "Aggregate functions: COUNT, SUM, AVG, MIN, MAX"
summary = "Boil a whole table down to one row: how many, how much, the average, the extremes."

[[exercise]]
prompt = "How many customers have an email address on file? Return the count, a single number."
solution = "SELECT COUNT(email) FROM customers"
hints = [
  "COUNT of a column counts the rows where that column isn't NULL.",
  "`SELECT COUNT(email) FROM customers`",
]

[[exercise]]
prompt = """
In one row, show three numbers about the reviews: how many reviews there
are, how many of them have a comment, and the average rating rounded to 2
decimal places.
"""
solution = "SELECT COUNT(*), COUNT(comment), ROUND(AVG(rating), 2) FROM reviews"
hints = [
  "`COUNT(*)` counts rows; `COUNT(comment)` counts only the comments that are there.",
  "`ROUND(AVG(rating), 2)` rounds the average.",
]

[[exercise]]
prompt = """
How many different products have ever been ordered? Count the different
`product_id`s in `order_items`.
"""
solution = "SELECT COUNT(DISTINCT product_id) FROM order_items"
hints = [
  "`COUNT(product_id)` counts every order line, so a product on five orders counts five times.",
  "`COUNT(DISTINCT product_id)`",
]

[[exercise]]
prompt = """
For House Blend (`product_id` 1), show in one row the number of units
sold (the total of `quantity`) and the revenue from them (the total of
`quantity` times `unit_price`, the price each was actually sold at).
"""
solution = "SELECT SUM(quantity), SUM(quantity * unit_price) FROM order_items WHERE product_id = 1"
hints = [
  "WHERE picks out House Blend's order lines, and the aggregates then add them up.",
  "`unit_price` is what the customer paid, and it wasn't always the list price: on Black Friday House Blend went for 11.25.",
  "`SELECT SUM(quantity), SUM(quantity * unit_price) FROM order_items WHERE product_id = 1`",
]
+++
So far every query has returned one row for each row of the table it
read. An **aggregate function** reads many rows and returns a single
value: a count, a total, an average. Use one without GROUP BY (the next
lesson) and the whole table is summed up in one row:

```sql
SELECT COUNT(*) FROM customers;
```

## The five

| function | returns |
|---|---|
| `COUNT(*)` | the number of rows |
| `COUNT(x)` | the number of rows where `x` isn't NULL |
| `SUM(x)` | the total of `x` |
| `AVG(x)` | the average (the mean) of `x` |
| `MIN(x)` and `MAX(x)` | the smallest and the largest `x` |

```sql
SELECT COUNT(*) AS products,
       MIN(price) AS cheapest,
       MAX(price) AS dearest,
       AVG(price) AS average,
       SUM(stock) AS units_in_stock
FROM products;
```

MIN and MAX work on text and dates too, in the order ORDER BY uses.
`MIN(joined_on)` is the day the first customer joined.

## Rows, values and different values

`COUNT(*)` counts rows. `COUNT(x)` counts the rows where `x` has a value,
so it skips NULLs. `COUNT(DISTINCT x)` counts the different values of `x`,
again leaving NULL out:

```sql
SELECT COUNT(*), COUNT(email), COUNT(city), COUNT(DISTINCT city)
FROM customers;
```

There are 16 customers, 14 with an email and 14 with a city, but only 9
different cities: three customers live in Seattle, and two each in
Vancouver, London and Portland.

Every aggregate skips NULLs, not just COUNT. `AVG(x)` is the total of the
values divided by *the number of values*, not by the number of rows.
Usually that's what you want. When it isn't, decide what a missing value
should count as, and say so: `AVG(COALESCE(x, 0))`.

## Aggregates after WHERE

WHERE runs first, so an aggregate sees only the rows WHERE kept:

```sql
SELECT COUNT(*) AS cancelled FROM orders WHERE status = 'cancelled';
```

An aggregate's argument can be any expression. An order line is worth
`quantity * unit_price`, so this is what order 21, on Black Friday, came
to:

```sql
SELECT SUM(quantity * unit_price) AS total
FROM order_items
WHERE order_id = 21;
```

`unit_price` is the price paid for the item, and it isn't always the
product's list `price`: on Black Friday the Burr Grinder sold for 79.00,
not 89.00. For revenue, `unit_price` is the column to add up.

## Rounding

AVG often comes out as a long fraction. **ROUND(x, 2)** rounds it to 2
decimal places:

```sql
SELECT AVG(rating), ROUND(AVG(rating), 2) FROM reviews;
```

## No rows in, one row out

An aggregate query without GROUP BY always returns exactly one row, even
when WHERE keeps nothing. COUNT says 0, and the others say NULL, since
nothing has no total, average or maximum:

```sql
SELECT COUNT(*), SUM(price), MAX(price) FROM products WHERE price > 1000;
```

Write `COALESCE(SUM(x), 0)` when you'd rather see 0.

## The bare-column trap

What should this return?

```sql
SELECT name, COUNT(*) FROM products;
```

`COUNT(*)` boils 20 rows down to one, but `name` has 20 different values.
SQLite runs the query anyway, and shows the `name` from one of the rows,
whichever it happened to see: a name that has nothing to do with the
count. Postgres refuses to run it:

```text
ERROR:  column "products.name" must appear in the GROUP BY clause or be used in an aggregate function
```

MySQL refuses it too, under its default settings. Treat SQLite's answer
as a bug in the query. A column beside an aggregate must either be grouped
by (next lesson) or be inside an aggregate itself.

> **SQLite.** There's one documented exception. With a single MIN() or
> MAX() in the query, SQLite takes the bare columns from the row that holds
> the minimum or maximum, so `SELECT name, MAX(price) FROM products` names
> the Burr Grinder. It's handy, but it's SQLite's alone, so don't build on
> it in SQL that may need to run elsewhere.
