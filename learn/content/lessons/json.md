+++
title = "Working with JSON"
summary = "Read values out of JSON text, turn its arrays into rows, and build JSON from rows."

[[exercise]]
prompt = """
For every category, return one column: a JSON object with its `id` and its
`name`, in that order, such as `{"id":1,"name":"Coffee beans"}`.
"""
solution = "SELECT json_object('id', id, 'name', name) FROM categories"
hints = [
  "`json_object` takes a key, its value, the next key, its value, and so on.",
  "The keys are text, so they go in single quotes. The values are the columns.",
  "`json_object('id', id, 'name', name)`",
]

[[exercise]]
prompt = """
The editor starts with a supplier's record as JSON, in a column called
`doc`. From it, show three columns: the supplier's `name`, the `city` inside
its `address`, and the second of the coffees it `grows`. All three are plain
text, without JSON's double quotes.
"""
starter = '''
SELECT doc -- replace doc with your three columns
FROM (
  SELECT '{"name": "Highland Roasters",
           "address": {"city": "Nairobi", "country": "Kenya"},
           "grows": ["SL28", "Ruiru 11", "Batian"]}' AS doc
) AS supplier;
'''
solution = '''
SELECT doc ->> 'name', doc ->> '$.address.city', doc ->> '$.grows[1]'
FROM (
  SELECT '{"name": "Highland Roasters",
           "address": {"city": "Nairobi", "country": "Kenya"},
           "grows": ["SL28", "Ruiru 11", "Batian"]}' AS doc
) AS supplier
'''
hints = [
  "`->>` gives a plain value. `->` gives JSON, so its text would keep the double quotes.",
  "A path starts at `$` and steps inward with dots: `doc ->> '$.address.city'`.",
  "Arrays count from 0, so the second coffee is `doc ->> '$.grows[1]'`.",
]

[[exercise]]
prompt = """
An order has arrived from a partner's website as JSON. The editor starts
with it, in a column called `doc`. Show one row for each of its `items`: the
product's `name` (the item's `product_id` is an `id` in `products`), the
item's `qty`, and the line's total at the list price (`price` times `qty`).
"""
starter = '''
SELECT doc -- one row per item, not one per order
FROM (
  SELECT '{"partner": "Mug Club",
           "items": [{"product_id": 1,  "qty": 2},
                     {"product_id": 6,  "qty": 1},
                     {"product_id": 17, "qty": 4}]}' AS doc
) AS incoming;
'''
solution = '''
SELECT p.name, i.value ->> 'qty', p.price * (i.value ->> 'qty')
FROM (
  SELECT '{"partner": "Mug Club",
           "items": [{"product_id": 1,  "qty": 2},
                     {"product_id": 6,  "qty": 1},
                     {"product_id": 17, "qty": 4}]}' AS doc
) AS incoming
JOIN json_each(incoming.doc, '$.items') AS i
JOIN products p ON p.id = i.value ->> 'product_id'
'''
hints = [
  "`json_each` makes a row for each element of an array. Join it on: `JOIN json_each(incoming.doc, '$.items') AS i`.",
  "`i.value` is one item, itself a JSON object: `i.value ->> 'qty'` is its quantity.",
  "Then join the products: `JOIN products p ON p.id = i.value ->> 'product_id'`.",
]

[[exercise]]
prompt = """
For each category, show its `name` and a JSON array of the names of its
products in alphabetical order (`["Almond Biscotti","Dark Chocolate Bar"]`
for Snacks).
"""
solution = '''
SELECT c.name, json_group_array(p.name ORDER BY p.name) AS products
FROM categories c
JOIN products p ON p.category_id = c.id
GROUP BY c.name
'''
hints = [
  "Join categories to products and GROUP BY the category's name.",
  "`json_group_array(value)` gathers a group's values into an array, as `string_agg` does into a list.",
  "An ORDER BY inside the call sorts the array: `json_group_array(p.name ORDER BY p.name)`.",
]
+++
Web services send and receive **JSON**, and a lot of it ends up in
databases: an order from a partner, a settings blob, a log entry. A JSON
**object** is a set of named values in braces, an **array** is a list in
brackets, and either can hold the other:

```text
{"name": "Highland Roasters",
 "address": {"city": "Nairobi", "country": "Kenya"},
 "grows": ["SL28", "Ruiru 11"]}
```

SQLite keeps JSON as ordinary text, and has functions and two operators to
look inside it.

## Reading a value: ->> and ->

`doc ->> 'key'` takes the value of a key out of an object:

```sql
SELECT doc ->> 'name' AS name, doc ->> 'since' AS since
FROM (SELECT '{"name": "Highland Roasters", "since": 1998}' AS doc) AS s;
```

(The derived table in FROM stands in for a table with a JSON column, which
the shop doesn't have.)

To reach further in, give a **path**. `$` is the whole document, `.key`
steps into an object, and `[n]` into an array, **counting from 0**:

```sql
SELECT doc ->> '$.address.city' AS city,
       doc ->> '$.grows[0]'     AS first_coffee,
       doc ->> '$.phone'        AS phone
FROM (
  SELECT '{"address": {"city": "Nairobi"}, "grows": ["SL28", "Batian"]}' AS doc
) AS s;
```

There's no `phone` in there, and that's no error: you get NULL. A misspelt
key gives NULL too, so if a column comes out empty, check the spelling.

`->` looks almost the same, but gives back **JSON** instead of a plain
value. Text keeps its double quotes, and an object stays an object:

```sql
SELECT doc ->> 'city' AS plain,
       doc -> 'city'  AS json,
       doc ->> 'city' = 'Nairobi' AS plain_matches,
       doc -> 'city'  = 'Nairobi' AS json_matches
FROM (SELECT '{"city": "Nairobi"}' AS doc) AS s;
```

The last column is 0, because `"Nairobi"` with quotes isn't `Nairobi`. Use
`->>` for a value to show or compare, and `->` for a piece of JSON to pass
on.

## An array into rows: json_each

SQL works on rows, so to filter, join or add up the elements of an array,
turn it into rows first. **json_each** goes in FROM, like a table, and gives
one row per element:

```sql
SELECT key, value
FROM json_each('["SL28", "Ruiru 11", "Batian"]');
```

`key` is the position and `value` the element. A second argument is a path
to the array inside a bigger document. When the elements are objects, `->>`
reads each one:

```sql
SELECT i.value ->> 'sku' AS sku, i.value ->> 'qty' AS qty
FROM json_each('{"items": [{"sku": "MUG-1", "qty": 2}, {"sku": "TEA-6", "qty": 1}]}',
               '$.items') AS i;
```

When the JSON is in a column, join json_each to the table that holds it.
Each row is then paired with the elements of its *own* array, so the join
needs no ON:

```sql
SELECT s.name, g.value AS coffee
FROM (
  SELECT 'Highland' AS name, '["SL28", "Batian"]' AS grows
  UNION ALL
  SELECT 'Riverside', '["Typica"]'
) AS s
JOIN json_each(s.grows) AS g;
```

## Rows into JSON

Going the other way, `json_object(key, value, …)` makes an object and
`json_array(value, …)` an array:

```sql
SELECT json_object('id', id, 'name', name, 'price', price) AS product
FROM products
WHERE category_id = 5;
```

**json_group_array** is an aggregate: it gathers a group's values into one
array. Put a json_object inside it and you have a whole document, ready to
send:

```sql
SELECT o.id,
  json_group_array(
    json_object('product', p.name, 'qty', oi.quantity) ORDER BY p.name
  ) AS items
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
JOIN products p     ON p.id = oi.product_id
WHERE o.customer_id = 1
GROUP BY o.id;
```

Don't build JSON by joining text with `||`. The first name with a double
quote in it breaks the result; these functions escape it for you.

## Checking and changing

`json_valid(text)` is 1 when the text is proper JSON. The other functions
stop with `malformed JSON` when it isn't. `json_set` returns a copy with a
value changed or added:

```sql
SELECT json_valid('{"a": 1}') AS good, json_valid('{"a": ') AS bad,
       json_set('{"a": 1}', '$.b', 2) AS added;
```

## JSON or columns?

A JSON column takes anything, which is both its charm and its problem.
Nothing checks that every row has a `city`, or spells it the same way, and
a search inside the JSON reads every row unless you index the expression.
So keep what you filter, join and add up in real columns, and use JSON for
what arrives in that form or differs from row to row.

> **Dialects.** Postgres has a `jsonb` type and the same `->` and `->>`, but
> after them it takes a key or a position, not a path: write
> `doc -> 'address' ->> 'city'`, or `doc #>> '{address,city}'`. There
> `->>` always gives text, so cast it to do arithmetic. Its
> `jsonb_array_elements` does json_each's job, and `jsonb_agg` that of
> json_group_array. MySQL has a `JSON` type, `->` and `->>` with paths, and
> `JSON_TABLE` to make rows.
