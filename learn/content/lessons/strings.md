+++
title = "Working with text"
summary = "Change case, measure, cut, search and join text, and roll rows up into a list."

[[exercise]]
prompt = """
Show each customer's `id` and their initials as one column: the first
letter of their first name, then the first letter of their last name (`AT`
for Ava Thompson).
"""
solution = '''
SELECT id, substr(first_name, 1, 1) || substr(last_name, 1, 1) AS initials
FROM customers
'''
hints = [
  "`substr(text, start, length)` cuts a piece out of text. Positions start at 1.",
  "`substr(first_name, 1, 1)` is the first letter. Join two of those with `||`.",
]

[[exercise]]
prompt = """
For every customer who has an email, show their `id` and the part of the
email before the `@` (`ava.thompson` for `ava.thompson@example.com`).
"""
solution = '''
SELECT id, substr(email, 1, instr(email, '@') - 1) AS username
FROM customers
WHERE email IS NOT NULL
'''
hints = [
  "`instr(email, '@')` is the position of the `@`.",
  "The part before it starts at 1 and is one character shorter than that position: `substr(email, 1, instr(email, '@') - 1)`.",
  "Leave out the customers with no email: `WHERE email IS NOT NULL`.",
]

[[exercise]]
prompt = """
Show every product's `name` and its price as a label: a dollar sign, then
the price with exactly two decimals (`$12.50`, `$8.50`, `$89.00`).
"""
solution = '''
SELECT name, '$' || format('%.2f', price) AS label
FROM products
'''
hints = [
  "Joining `'$' || price` gives `$12.5`: a number turned into text keeps only the digits it needs.",
  "`format('%.2f', price)` (or `printf`) writes a number with two decimals, as text.",
  "`'$' || format('%.2f', price)`",
]

[[exercise]]
prompt = """
For each category, show its `name` and a list of the names of its products,
in alphabetical order, separated by a comma and a space
(`Almond Biscotti, Dark Chocolate Bar` for Snacks).
"""
solution = '''
SELECT c.name, string_agg(p.name, ', ' ORDER BY p.name) AS products
FROM categories c
JOIN products p ON p.category_id = c.id
GROUP BY c.name
'''
hints = [
  "Join categories to products and GROUP BY the category name.",
  "`string_agg(text, separator)` (or `group_concat`) joins a group's values into one text.",
  "An ORDER BY inside the call sorts the list: `string_agg(p.name, ', ' ORDER BY p.name)`.",
]
+++
Text is most of what a shop's database holds: names, emails, cities. SQL
has a small toolbox of functions for it. They work on one value at a time,
like arithmetic, so you use them in SELECT, WHERE, ORDER BY, anywhere.

## Case and length

`upper()` and `lower()` change the case. `length()` counts the
characters.

```sql
SELECT name, upper(name) AS shouting, lower(name) AS quiet, length(name) AS letters
FROM products;
```

`lower()` is the usual way to compare text without caring about case:
`WHERE lower(email) = 'ava.thompson@example.com'` finds the address
however it was typed in.

> **Tip.** SQLite's `upper()` and `lower()` only change the letters A to Z:
> `upper('café')` is `CAFé`. Postgres and MySQL handle accented letters.

## Cutting text: substr

`substr(text, start, length)` takes a piece of the text. Positions count
from 1. Leave the length out to take everything to the end, and a negative
start counts back from the end.

```sql
SELECT name,
  substr(name, 1, 3) AS first_three,
  substr(name, 7) AS from_the_7th,
  substr(name, -4) AS last_four
FROM products;
```

## Finding text: instr

`instr(text, piece)` is the position where `piece` first appears, or 0 if
it doesn't. On its own that's a number. With substr, it cuts text at a
character you don't know the position of. The domain of an email is
everything after the `@`:

```sql
SELECT email,
  instr(email, '@') AS at_sign,
  substr(email, instr(email, '@') + 1) AS domain
FROM customers
WHERE email IS NOT NULL;
```

## Trimming and replacing

`trim()` removes spaces from both ends, and `ltrim()` and `rtrim()` from
the left or right only. Give them a second argument to remove other
characters instead. Text typed in by people often has stray spaces, so
trimming before you compare is a good habit.

```sql
SELECT trim('  Earl Grey  ') AS trimmed,
  ltrim('0042', '0') AS no_zeros,
  rtrim('Tea!!!', '!') AS calm;
```

`replace(text, find, with)` replaces every occurrence:

```sql
SELECT name, lower(replace(name, ' ', '-')) AS slug
FROM products;
```

## Joining text: || and concat

`||` joins text, as you saw in the expressions lesson. Its catch is NULL:
anything joined to NULL is NULL. Mia Johnson has no email, so her whole
line comes out NULL:

```sql
SELECT first_name || ' <' || email || '>' AS contact
FROM customers;
```

`concat()` treats NULL as empty text instead, and `concat_ws(separator,
…)` puts a separator between the values and skips the NULLs altogether.
That's what you want for an address, where any part may be missing:

```sql
SELECT first_name,
  concat(first_name, ' <', email, '>') AS contact,
  concat_ws(', ', city, country) AS place
FROM customers;
```

Harper Davis has no city, and her place is `UK`, with no stray comma.

## Formatting numbers: format

A number joined to text keeps only the digits it needs, so `'$' || 8.50`
is `$8.5`. `format()` (also called `printf()`) writes values into a
template, the way C's printf does: `%s` is text, `%d` a whole number,
`%.2f` a number with two decimals, and a width pads it.

```sql
SELECT format('%-20s %6.2f', name, price) AS line,
  format('#%05d', id) AS code
FROM products;
```

The result is text, so sort and compute on the number, and format it last.

## Rolling rows up into a list

`string_agg(value, separator)` is an aggregate. It joins the values of a
group into one text, the way SUM adds them up. An ORDER BY inside the call
sets the order of the list:

```sql
SELECT customer_id,
  string_agg(status, ', ' ORDER BY ordered_at) AS statuses
FROM orders
GROUP BY customer_id;
```

`group_concat(value, separator)` is the same thing under its older
SQLite name. Without an ORDER BY inside, the order of the list is whatever
order the rows happened to come in.

> **Dialects.** These functions differ more than most. To find text,
> Postgres has `strpos(email, '@')` and the standard
> `position('@' IN email)`, and MySQL has `LOCATE('@', email)` (and
> `INSTR` too). Postgres and MySQL both accept `substr`, and also spell it
> `SUBSTRING(email FROM 1 FOR 3)` (Postgres) or `SUBSTRING(email, 1, 3)`
> (MySQL). In MySQL, `CONCAT` gives NULL if any part is NULL, though
> `CONCAT_WS` skips them, and `LENGTH` counts bytes (use `CHAR_LENGTH` for
> characters). Postgres's `format` has no `%d` or `%.2f`, so numbers are
> formatted with `to_char(price, 'FM990.00')`. The list aggregate is
> `string_agg(name, ', ' ORDER BY name)` in Postgres and
> `GROUP_CONCAT(name ORDER BY name SEPARATOR ', ')` in MySQL. SQLite has had
> `string_agg` since 3.44.
