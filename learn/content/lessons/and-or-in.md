+++
title = "Combining conditions: AND, OR, NOT, IN"
summary = "Join conditions with AND and OR, turn one around with NOT, and match a list with IN."

[[exercise]]
prompt = """
The shop restocks every product with fewer than 10 left, except the
discontinued ones (`discontinued` is 1), which it no longer sells. List
the `name` and `stock` of the products to restock.
"""
solution = "SELECT name, stock FROM products WHERE stock < 10 AND discontinued = 0"
hints = [
  "Two conditions that must both hold: join them with AND.",
  "`WHERE stock < 10 AND discontinued = 0`",
]

[[exercise]]
prompt = """
Show the `id`, `customer_id` and `status` of every order that is still on
its way: its status is `placed` or `shipped`. Use IN.
"""
solution = "SELECT id, customer_id, status FROM orders WHERE status IN ('placed', 'shipped')"
require = ["IN"]
hints = [
  "IN takes a list of values in parentheses.",
  "`WHERE status IN ('placed', 'shipped')`",
]

[[exercise]]
prompt = """
List the `name` and `price` of every coffee or tea product (`category_id`
1 or 2) that costs more than 15.
"""
solution = "SELECT name, price FROM products WHERE (category_id = 1 OR category_id = 2) AND price > 15"
hints = [
  "`category_id = 1 OR category_id = 2 AND price > 15` returns every coffee, whatever it costs: AND goes first.",
  "Put the OR in parentheses, or say `category_id IN (1, 2)`.",
  "`WHERE (category_id = 1 OR category_id = 2) AND price > 15`",
]

[[exercise]]
prompt = """
Show the `first_name`, `last_name` and `country` of every customer outside
North America (not in the `USA` or `Canada`) who joined during 2025.
"""
solution = '''
SELECT first_name, last_name, country
FROM customers
WHERE country NOT IN ('USA', 'Canada')
  AND joined_on BETWEEN '2025-01-01' AND '2025-12-31'
'''
hints = [
  "Two conditions, both required: one on `country`, one on `joined_on`.",
  "`country NOT IN ('USA', 'Canada')` leaves out both countries at once.",
  "`joined_on` is a plain date, so `joined_on BETWEEN '2025-01-01' AND '2025-12-31'` is 2025.",
]
+++
A WHERE clause can test several things at once. **AND** and **OR** join
two conditions into one, and **NOT** turns one around.

## AND

`a AND b` is true when both `a` and `b` are. Each AND narrows the result:

```sql
SELECT name, price
FROM products
WHERE category_id = 1 AND price < 14;
```

Coffee beans (category 1) that cost under 14: House Blend and Decaf Swiss
Water.

Two conditions on one column make a range. On a timestamp this is the
safest way to say *during June 2025*: from the first moment of June up to,
but not including, the first moment of July. Nothing on 30 June can slip
out, whatever its time.

```sql
SELECT id, ordered_at
FROM orders
WHERE ordered_at >= '2025-06-01' AND ordered_at < '2025-07-01';
```

## OR

`a OR b` is true when either is, or both. Each OR widens the result:

```sql
SELECT first_name, last_name, country
FROM customers
WHERE country = 'Canada' OR country = 'UK';
```

## NOT

`NOT a` is true when `a` is false. `WHERE NOT discontinued = 1` keeps the
products still for sale, as `WHERE discontinued <> 1` would. NOT reads
best in front of a whole condition in parentheses:

```sql
SELECT name, price, stock
FROM products
WHERE NOT (price > 20 OR stock = 0);
```

That keeps the products that cost 20 or less *and* are in stock.
`NOT (a OR b)` is the same as `NOT a AND NOT b`, which is easy to get
backwards in your head, and a good reason to let NOT do the work.

## AND binds tighter than OR

SQL works out NOT first, then AND, then OR, the way `*` comes before `+`
in arithmetic. That order is behind one of the commonest bugs in SQL. Say
you want the coffee or tea that costs under 10:

```sql
SELECT name, price
FROM products
WHERE category_id = 1 OR category_id = 2 AND price < 10;
```

Every coffee comes back, the 16.00 one too. SQL read the condition as
`category_id = 1 OR (category_id = 2 AND price < 10)`, so the price test
only applied to tea. Parentheses say what you meant:

```sql
SELECT name, price
FROM products
WHERE (category_id = 1 OR category_id = 2) AND price < 10;
```

Now only the three teas under 10 come back. No coffee is that cheap.

> **Tip.** Whenever a condition mixes AND and OR, write the parentheses,
> even where the default happens to be what you want. The next reader
> shouldn't have to work out the precedence to know what the query does.

## IN

`x IN (a, b, c)` is short for `x = a OR x = b OR x = c`. It's shorter to
write, and because it is a single condition, precedence can't split it
the way it splits a chain of ORs:

```sql
SELECT first_name, last_name, country
FROM customers
WHERE country IN ('Canada', 'UK', 'France');
```

**NOT IN** is the opposite: the value is none of those in the list.

```sql
SELECT id, status
FROM orders
WHERE status NOT IN ('delivered', 'cancelled');
```

> **Tip.** NOT IN has a nasty surprise in store when its list holds a
> NULL. The lesson on NULL shows it.

One last thing to keep apart: the AND in `price BETWEEN 10 AND 16` belongs
to BETWEEN, and is not the logical AND. In
`price BETWEEN 10 AND 16 AND stock > 0`, the second AND is the logical
one.
