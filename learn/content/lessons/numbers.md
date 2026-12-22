+++
title = "Working with numbers"
summary = "Round, convert and divide numbers, and know where floating point bites."

[[exercise]]
prompt = """
Show every product's `name`, its `price`, and its price with New York City's
8.875% sales tax added, rounded to 2 decimal places.
"""
# 8.875% and not a round 8%: the prices are in quarters, and 8% of a quarter
# is whole cents, so an answer that forgot to round would pass. At this rate
# every price needs it, and none lands on a half cent, where two right ways
# of writing the sum could round apart.
solution = '''
SELECT name, price, ROUND(price * 1.08875, 2) AS with_tax
FROM products
'''
hints = [
  "Adding 8.875% is multiplying by 1.08875.",
  "`ROUND(x, 2)` rounds to 2 decimal places: `ROUND(price * 1.08875, 2)`.",
]

[[exercise]]
prompt = """
The warehouse packs stock into boxes of 6. For every product, show its
`name`, its `stock`, the number of full boxes it fills, and how many items
are left over.
"""
solution = '''
SELECT name, stock, stock / 6 AS full_boxes, stock % 6 AS left_over
FROM products
'''
hints = [
  "`stock` is an integer, so `stock / 6` drops the remainder: that is the full boxes.",
  "`%` gives the remainder: `stock % 6`.",
]

[[exercise]]
prompt = """
Show every product's `name`, its price in cents as a whole number (12.50
becomes 1250), and what `typeof()` says that value is, which should be
`integer`.
"""
solution = '''
SELECT name,
  CAST(price * 100 AS INTEGER) AS cents,
  typeof(CAST(price * 100 AS INTEGER)) AS kind
FROM products
'''
hints = [
  "`price * 100` has the right value, but `price` is REAL, so the product is a REAL too (1250.0).",
  "`CAST(… AS INTEGER)` makes it an integer.",
  "`typeof(CAST(price * 100 AS INTEGER))` is the third column.",
]

[[exercise]]
prompt = """
For each order `status`, show the status, the number of orders with it,
and the percentage of all orders that is, rounded to 1 decimal place (3 of
the 31 orders are cancelled, so cancelled is 9.7).
"""
solution = '''
SELECT status,
  COUNT(*) AS orders,
  ROUND(100.0 * COUNT(*) / (SELECT COUNT(*) FROM orders), 1) AS pct
FROM orders
GROUP BY status
'''
hints = [
  "GROUP BY status gives each status's count. The count of all orders is a subquery: `(SELECT COUNT(*) FROM orders)`.",
  "Two integer counts divide to an integer. Start with `100.0 *` so the arithmetic is done in decimals.",
  "`ROUND(100.0 * COUNT(*) / (SELECT COUNT(*) FROM orders), 1)`",
]
+++
Prices, quantities, counts and averages: most reports are arithmetic.
This lesson covers the functions for numbers and the three things that
trip people up: integer division, types, and floating point.

## Rounding

`round(x, digits)` rounds to that many decimal places, and `round(x)` to a
whole number. `ceil()` rounds up, `floor()` rounds down, and `abs()` drops
the sign.

```sql
SELECT name, price,
  round(price) AS nearest,
  ceil(price) AS up,
  floor(price) AS down,
  round(price * 1.2, 2) AS with_vat
FROM products;
```

`round` goes half away from zero: `round(2.5)` is 3 and `round(-2.5)` is
-3. SQLite has the rest of the usual math functions too: `sqrt()`,
`power()`, `ln()`, `log10()`, `pi()` and more.

## Types: typeof and CAST

Every value in SQLite has a type of its own, whatever its column says:
`integer`, `real`, `text`, `blob` or `null`. `typeof()` tells you which.

```sql
SELECT typeof(42), typeof(4.2), typeof('42'), typeof(NULL),
  typeof(price) AS price_is, typeof(stock) AS stock_is
FROM products
WHERE id = 1;
```

`CAST(value AS type)` converts. CAST to INTEGER cuts off the decimals
(toward zero, so -2.7 becomes -2). That's not rounding: round first if
you want the nearest. Text converts to a number too.

```sql
SELECT CAST(12.75 AS INTEGER) AS cut,
  CAST(round(12.75) AS INTEGER) AS rounded,
  CAST('42' AS INTEGER) + 1 AS from_text,
  CAST(stock AS TEXT) || ' left' AS label,
  CAST('abc' AS INTEGER) AS not_a_number
FROM products
WHERE id = 1;
```

The last one is a warning. SQLite never fails a CAST: it uses as much of
the text as looks like a number, and text that doesn't start with one
becomes 0. Postgres would stop with an error.

## Integer division, again

You saw that `7 / 2` is 3. It matters most where you least expect it:
dividing a SUM or a COUNT, which are integers when their inputs are.

```sql
SELECT SUM(rating) / COUNT(*) AS whole, AVG(rating) AS avg_rating
FROM reviews;
```

AVG always gives a decimal. When you divide yourself, make one side a
decimal **before** the division happens. For a percentage, that means
putting `100.0` first:

```sql
SELECT
  COUNT(*) FILTER (WHERE status = 'cancelled') / COUNT(*) * 100 AS zero,
  100 * COUNT(*) FILTER (WHERE status = 'cancelled') / COUNT(*) AS truncated,
  100.0 * COUNT(*) FILTER (WHERE status = 'cancelled') / COUNT(*) AS exact
FROM orders;
```

The first is 0: 3 / 31 is 0 in integers, and 0 times 100 is still 0. The
second is 9: 300 / 31, cut short. `100.0 * part / whole` gives 9.677…,
which you then round.

## Remainders: %

`%` is the remainder after integer division (also called modulo). It
answers "is this even?" (`id % 2 = 0`) and "how many are left over?":

```sql
SELECT id, id % 2 = 0 AS is_even, id % 10 AS last_digit
FROM orders;
```

In SQLite, `%` works on integers: `17.5 % 5` is 2, as both sides are cut
to integers first. `mod(17.5, 5)` is the one that gives 2.5.

## Floating point

REAL numbers are stored in binary, and most decimal fractions have no
exact binary form, just as 1/3 has none in decimal. So:

```sql
SELECT 0.1 + 0.2 AS total, 0.1 + 0.2 = 0.3 AS equal, round(2.675, 2) AS rounded;
```

The sum is 0.30000000000000004, so it isn't equal to 0.3, and 2.675 is
really 2.67499999… so it rounds down. The error is tiny, but `=` sees it,
and a long SUM of money adds the errors up.

That's why money is often stored as **integer cents** (1250, not 12.50),
or in an exact decimal type where the database has one. Bean & Leaf's
prices are all in quarters (12.50, 13.75, 15.25), which binary does store
exactly. That's on purpose, so no answer in this course turns on a
rounding error.

> **Dialects.** Postgres divides integers the same way. Its exact
> `NUMERIC` type is the usual one for money, and `round(x, 2)` needs a
> NUMERIC (`round(price::numeric, 2)` if price is a float). MySQL's `/`
> always gives a decimal (`7 / 2` is 3.5000), and `DIV` divides integers.
> MySQL casts to `SIGNED` rather than `INTEGER`, and has an exact `DECIMAL`
> type. `typeof()` is SQLite's alone: Postgres has `pg_typeof(x)`.
