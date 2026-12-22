+++
title = "Expressions and aliases"
summary = "Compute new columns with arithmetic and text, and name them with AS."

[[exercise]]
prompt = """
For every product, show its `name` and the value of its stock on hand
(`price` times `stock`), named `stock_value`.
"""
solution = "SELECT name, price * stock AS stock_value FROM products"
names = true
hints = [
  "Multiply two columns with `*`: `price * stock`.",
  "Name the computed column with `AS stock_value`.",
]

[[exercise]]
prompt = """
Show each customer's full name as one column called `full_name`: their
first name, a space, then their last name (for example `Ava Thompson`).
"""
solution = "SELECT first_name || ' ' || last_name AS full_name FROM customers"
names = true
hints = [
  "`||` joins two pieces of text together.",
  "A space is the text `' '`: `first_name || ' ' || last_name`.",
]

[[exercise]]
prompt = """
For every order item, show `order_id`, `product_id`, and the line's total
(`quantity` times `unit_price`) as `line_total`.
"""
solution = "SELECT order_id, product_id, quantity * unit_price AS line_total FROM order_items"
names = true
hints = [
  "The table is `order_items`, and it already has `quantity` and `unit_price`.",
  "Two plain columns, then a computed one with a name: `quantity * unit_price AS line_total`.",
]
+++
A column in a SELECT doesn't have to be a column of the table. It can be
any **expression**: arithmetic, text, a function call, a constant.

```sql
SELECT name, price, price * 1.2
FROM products;
```

The arithmetic operators are `+`, `-`, `*`, `/` and `%` (remainder).
Parentheses group as you'd expect: `(price - 2) * stock`.

## Naming a column with AS

The computed column above is named after its expression: `price * 1.2`.
That's awkward to read and to refer to. **AS** gives a column a name of
your choosing:

```sql
SELECT name, price * 1.2 AS price_with_tax
FROM products;
```

An alias works on plain columns too (`SELECT name AS product`). The `AS`
is optional, so `price * 1.2 price_with_tax` means the same. Writing it
keeps the intent plain. To use spaces or capitals in a name, quote it with
double quotes: `AS "Price with tax"`.

## Text

Text values go in **single quotes**: `'Seattle'`. Double quotes are for
names (of columns and tables), which is an easy thing to mix up. `||`
joins (concatenates) text:

```sql
SELECT name || ' (' || stock || ' left)' AS label
FROM products;
```

A number joined to text becomes text, so `stock` above needs no
conversion.

> **Dialects.** Postgres and SQLite use `||` for concatenation. MySQL reads
> `||` as OR by default; there you write `CONCAT(first_name, ' ', last_name)`.
> SQLite and Postgres have `concat()` too.

## Integer division

Dividing two integers gives an integer in SQLite (and Postgres): `7 / 2`
is `3`. (In MySQL it's 3.5.) Make one side a decimal to get a decimal result:

```sql
SELECT 7 / 2 AS whole, 7 / 2.0 AS exact, 7 % 2 AS remainder;
```

A SELECT with no FROM, like that one, is a quick way to try an expression.
