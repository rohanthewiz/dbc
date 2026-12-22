+++
title = "Missing values: NULL"
summary = "What NULL means, how to find it, and why = NULL never matches."

[[exercise]]
prompt = "Show the `first_name` and `last_name` of every customer with no email address on file."
solution = "SELECT first_name, last_name FROM customers WHERE email IS NULL"
hints = [
  "`email = NULL` is never true, not even for a missing email.",
  "`WHERE email IS NULL`",
]

[[exercise]]
prompt = """
Show the `first_name`, `last_name` and `city` of every customer who
doesn't live in Seattle. A customer whose city we don't know isn't known
to live in Seattle either, so include them too.
"""
solution = "SELECT first_name, last_name, city FROM customers WHERE city <> 'Seattle' OR city IS NULL"
hints = [
  "Try `WHERE city <> 'Seattle'` first, and look for Ethan and Harper.",
  "For a NULL city, `city <> 'Seattle'` is unknown, not true. Add those customers back with OR.",
  "`WHERE city <> 'Seattle' OR city IS NULL`",
]

[[exercise]]
prompt = """
Show each customer's `first_name`, `last_name`, and a third column with
their email, or the text `no email` for a customer who has none.
"""
solution = "SELECT first_name, last_name, COALESCE(email, 'no email') FROM customers"
hints = [
  "COALESCE returns the first of its arguments that isn't NULL.",
  "`COALESCE(email, 'no email')`",
]

[[exercise]]
prompt = """
Show each customer's `first_name` and, as one piece of text, where they
live: their city, a comma and a space, then their country
(`Seattle, USA`). For a customer with no city, show just the country
(`USA`).
"""
solution = "SELECT first_name, COALESCE(city || ', ', '') || country FROM customers"
hints = [
  "`city || ', ' || country` is NULL when the city is: one NULL makes the whole concatenation NULL.",
  "Build the part that can be NULL, `city || ', '`, and use COALESCE to turn it into empty text when it is.",
  "`COALESCE(city || ', ', '') || country`",
]
+++
**NULL** marks a value that is missing: unknown, or not applicable. It
isn't zero, and it isn't empty text. A customer whose email is NULL has no
email on file. One whose email was `''` would have an email that is
empty, which is a different (and odd) claim.

The shop has NULLs on purpose. Two customers have no email and two have
no city, orders that haven't shipped have no `shipped_on`, and some
reviews have a rating but no comment.

## IS NULL

To find the missing values, use **IS NULL**. For the ones that are there,
use **IS NOT NULL**:

```sql
SELECT first_name, last_name, email
FROM customers
WHERE email IS NULL;
```

The natural-looking `= NULL` runs without an error, and finds nothing:

```sql
SELECT first_name, last_name FROM customers WHERE email = NULL;
```

## Why = NULL is never true

NULL means *unknown*, and comparing with an unknown value gives an
unknown answer. Is a missing email equal to NULL? Unknown. Is it equal to
`'ava.thompson@example.com'`? Also unknown. So every comparison with
NULL, `NULL = NULL` included, comes out NULL rather than true or false:

```sql
SELECT NULL = NULL, NULL <> 1, NULL > 0, 1 = 1;
```

This is **three-valued logic**: a condition is true, false or unknown.
WHERE keeps a row only when its condition is *true*, so the unknown rows
drop out just as the false ones do. AND, OR and NOT treat unknown with
common sense:

| expression | result | because |
|---|---|---|
| `true AND NULL` | NULL | it depends on the unknown |
| `false AND NULL` | false | it's false whatever the unknown is |
| `true OR NULL` | true | it's true whatever the unknown is |
| `false OR NULL` | NULL | it depends on the unknown |
| `NOT NULL` | NULL | the opposite of unknown is unknown |

The danger is that rows go missing without a word. Here are the customers
who don't live in Seattle, or so it seems:

```sql
SELECT first_name, city FROM customers WHERE city <> 'Seattle';
```

Ethan and Harper aren't there. Their city is NULL, so `city <> 'Seattle'`
is unknown for them. If they belong in the answer, say so:

```sql
SELECT first_name, city
FROM customers
WHERE city <> 'Seattle' OR city IS NULL;
```

## IS and IS NOT compare NULLs too

`=` and `<>` have no answer when one side is NULL. **IS** and **IS NOT** do.
They treat NULL as a value like any other, the same only as another NULL, so
the result is always true or false. That makes the last query shorter:

```sql
SELECT first_name, city
FROM customers
WHERE city IS NOT 'Seattle';
```

The same 13 customers come back, Ethan and Harper among them. `IS NULL` is
just this comparison with NULL on the right.

> **Dialects.** IS with an ordinary value on the right is SQLite's own. The
> standard says it at more length: `city IS DISTINCT FROM 'Seattle'` (and
> `IS NOT DISTINCT FROM` for *the same*), which Postgres has, and SQLite
> since 3.39. MySQL has `<=>` for *the same*: `NOT (city <=> 'Seattle')`.

## NULL spreads

Arithmetic or concatenation with a NULL gives NULL. One unknown part
makes the whole unknown:

```sql
SELECT first_name,
       first_name || ' <' || email || '>' AS contact,
       NULL + 1 AS plus_one
FROM customers;
```

Mia's and Ethan's `contact` is NULL, not `Mia <>`.

> **Dialects.** `||` gives NULL in Postgres too. The `concat()` function
> skips NULLs in SQLite and Postgres (`concat('a', NULL)` is `'a'`), but
> MySQL's `CONCAT()` returns NULL if any argument is NULL.

## COALESCE, IFNULL and NULLIF

**COALESCE** returns the first of its arguments that isn't NULL. It's how
you put a value in place of a missing one:

```sql
SELECT first_name,
       COALESCE(email, 'no email') AS email,
       COALESCE(city, 'unknown') AS city
FROM customers;
```

It takes any number of arguments: `COALESCE(a, b, c)` tries `a`, then
`b`, then `c`. **IFNULL(a, b)** is a two-argument version, in SQLite and
MySQL.

**NULLIF(a, b)** goes the other way. It gives NULL when `a` equals `b`,
and `a` when it doesn't, which turns a stand-in value into a real NULL:

```sql
SELECT name, stock, NULLIF(stock, 0) AS on_hand
FROM products
WHERE stock < 10;
```

Its everyday use is guarding a division: `total / NULLIF(count, 0)` is
NULL instead of an error when the count is 0.

> **Dialects.** Postgres has COALESCE and NULLIF but no IFNULL, and SQL
> Server calls it ISNULL. COALESCE is standard and works everywhere, so
> reach for it first. Dividing by zero is an error in Postgres; SQLite and
> MySQL return NULL.

## The NOT IN trap

`x IN (1, 2, NULL)` still finds 1 and 2. It means
`x = 1 OR x = 2 OR x = NULL`, and an OR needs only one true part.
`x NOT IN (1, 2, NULL)` means `x <> 1 AND x <> 2 AND x <> NULL`, and the
last part is unknown for every row. An AND with an unknown part can never
be true, so **NOT IN with a NULL in its list matches nothing at all**:

```sql
SELECT name FROM products WHERE id IN (1, 2, NULL);
SELECT name FROM products WHERE id NOT IN (1, 2, NULL);
```

Nobody types a NULL into a list on purpose. It gets there when the list
comes from data, as it will once you write `NOT IN (SELECT …)` in the
chapter on subqueries. Remember this for then.

The same logic works from the other side: `referred_by NOT IN (1, 2)`
leaves out every customer whose `referred_by` is NULL, since comparing
NULL with 1 or 2 is unknown too.
