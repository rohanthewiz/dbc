+++
title = "Filtering rows with WHERE"
summary = "Keep only the rows you want, by comparing columns with values."

[[exercise]]
prompt = "List the `name` of every product that is out of stock (its `stock` is 0)."
solution = "SELECT name FROM products WHERE stock = 0"
hints = [
  "WHERE goes after FROM and compares a column with a value.",
  "`WHERE stock = 0`",
]

[[exercise]]
prompt = """
Show the `first_name`, `last_name` and `country` of every customer who
lives outside the USA (whose `country` is not `USA`).
"""
solution = "SELECT first_name, last_name, country FROM customers WHERE country <> 'USA'"
hints = [
  "Not equal is `<>` (or `!=`).",
  "Text goes in single quotes: `WHERE country <> 'USA'`.",
]

[[exercise]]
prompt = """
List the `name` and `price` of every product that costs from 10 to 16,
both ends included. Use BETWEEN.
"""
solution = "SELECT name, price FROM products WHERE price BETWEEN 10 AND 16"
require = ["BETWEEN"]
hints = [
  "BETWEEN takes the low end, then AND, then the high end.",
  "`WHERE price BETWEEN 10 AND 16`. Both ends count, so Masala Chai (10.00) and Ethiopia Yirgacheffe (16.00) are in.",
]

[[exercise]]
prompt = """
Black Friday was 28 November 2025. Show the `id` and `ordered_at` of every
order placed that day. Careful: `ordered_at` holds a time as well as a
date.
"""
solution = "SELECT id, ordered_at FROM orders WHERE ordered_at BETWEEN '2025-11-28' AND '2025-11-28 23:59:59'"
hints = [
  "`ordered_at = '2025-11-28'` finds nothing: every `ordered_at` goes on with a time, so none is exactly that text.",
  "Every moment of that day sorts from `'2025-11-28'` up to `'2025-11-28 23:59:59'`, so BETWEEN those two has them all.",
  "`WHERE ordered_at BETWEEN '2025-11-28' AND '2025-11-28 23:59:59'`",
]
+++
**WHERE** keeps the rows for which a condition is true and drops the rest.
It comes after FROM:

```sql
SELECT name, price
FROM products
WHERE price > 20;
```

SQL reads each row of `products`, works out `price > 20` for it, and keeps
the row only if the answer is yes. The condition can use any column of the
table, including ones you don't select.

## Comparing

| operator | means |
|---|---|
| `=` | equal |
| `<>` or `!=` | not equal |
| `<` and `<=` | less than, less than or equal |
| `>` and `>=` | greater than, greater than or equal |

Equality is a single `=`. (SQLite also accepts `==`, but other databases
don't.) `<>` is the standard spelling of *not equal*, and `!=` works in
every database you're likely to meet.

```sql
SELECT name, stock FROM products WHERE stock <= 10;
```

SQLite has no true/false type, so the shop stores a yes/no flag as 0 or 1.
The discontinued products are `WHERE discontinued = 1`.

## Text

Compare text with a value in single quotes:

```sql
SELECT first_name, last_name, city
FROM customers
WHERE country = 'Canada';
```

`=` on text is exact, case included: `country = 'canada'` finds no one.
The other operators compare text alphabetically, character by character,
so `last_name < 'D'` finds the names that start with A, B or C. Capitals
come before lower-case letters in that order (`'Zebra' < 'apple'` is
true), because SQLite compares character codes.

> **Dialects.** Postgres compares text case-sensitively too. MySQL's usual
> collations ignore case, so there `country = 'canada'` does match `Canada`.

## Dates are text that sorts

The shop's dates are text in ISO 8601 form: `'2025-06-01'`, or
`'2025-06-09 13:30:00'` with a time. Comparing them as text gives the
right answer, because the form puts the biggest unit first (year, then
month, then day) and pads every part to a fixed width. Two dates first
differ at the biggest unit that differs, so alphabetical order is time
order:

```sql
SELECT first_name, last_name, joined_on
FROM customers
WHERE joined_on >= '2025-06-01';
```

A date written `'06/01/2025'` wouldn't work. It starts with the month, so
as text `'12/01/2024'` comes after `'06/01/2025'`. That's why ISO dates are
the ones to store.

Timestamps need one more thought. `'2025-06-28 18:15:00'` starts with
`'2025-06-28'` and goes on, so it sorts *after* it. A condition
`ordered_at <= '2025-06-28'` therefore misses everything placed during
the 28th:

```sql
SELECT id, ordered_at FROM orders WHERE ordered_at <= '2025-06-28';
SELECT id, ordered_at FROM orders WHERE ordered_at < '2025-06-29';
```

The first leaves out order 12, placed on the evening of 28 June. The
second asks for everything *before the next day*, and includes it.

## BETWEEN

`x BETWEEN low AND high` is true when `x` is from `low` to `high`, **both
ends included**:

```sql
SELECT name, price
FROM products
WHERE price BETWEEN 10 AND 16;
```

Masala Chai at 10.00 and Ethiopia Yirgacheffe at 16.00 are both in. Put
the low end first: `BETWEEN 16 AND 10` is never true. `NOT BETWEEN` keeps
what lies outside the range.

BETWEEN works on text and dates as well.
`joined_on BETWEEN '2025-01-01' AND '2025-12-31'` is everyone who joined
in 2025, since `joined_on` is a plain date. On a timestamp, remember that
a high end of `'2025-12-31'` stops at midnight, at the very start of that
day.

## Where WHERE goes

A query's clauses are written in a fixed order. So far it is:

```text
SELECT columns
FROM table
WHERE condition
```

The coming lessons add more clauses (ORDER BY, LIMIT, GROUP BY, HAVING),
each with its own place in that order. Writing one in the wrong place is a
syntax error, not a different query.
