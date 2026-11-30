+++
title = "Removing rows with DELETE"
summary = "Delete the rows you mean, and see why the WHERE matters even more here."

[[exercise]]
prompt = """
Ethan Brown (customer 10) has asked the shop to close his account. He has
no orders and no reviews. Delete his row from `customers`.
"""
solution = "DELETE FROM customers WHERE id = 10"
verify = '''
SELECT id FROM customers ORDER BY id;
'''
hints = [
  "`DELETE FROM customers WHERE …`. There's no column list: a DELETE removes whole rows.",
  "`WHERE id = 10`",
]

[[exercise]]
prompt = "Delete every review with a `rating` below 3."
solution = "DELETE FROM reviews WHERE rating < 3"
verify = '''
SELECT id FROM reviews ORDER BY id;
'''
hints = [
  "Run the WHERE as a SELECT first: `SELECT * FROM reviews WHERE rating < 3`.",
  "Then replace `SELECT * FROM` with `DELETE FROM`.",
]

[[exercise]]
prompt = """
Cancelled orders are clutter. Delete every order whose `status` is
`cancelled`, and their rows in `order_items` too, so that no item is left
pointing at an order that's gone.
"""
solution = '''
DELETE FROM order_items
WHERE order_id IN (SELECT id FROM orders WHERE status = 'cancelled');

DELETE FROM orders WHERE status = 'cancelled'
'''
verify = '''
SELECT id FROM orders ORDER BY id;
SELECT order_id, product_id FROM order_items ORDER BY order_id, product_id;
'''
hints = [
  "It takes two DELETEs, one for each table.",
  "The order matters: delete the items first. Once the orders are gone, nothing says which items were theirs.",
  "`DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE status = 'cancelled')`, then the orders.",
]

[[exercise]]
prompt = """
Tidy up the customer list: delete every customer who has never placed an
order and never written a review.
"""
solution = '''
DELETE FROM customers
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = customers.id)
  AND NOT EXISTS (SELECT 1 FROM reviews r WHERE r.customer_id = customers.id)
'''
verify = '''
SELECT id FROM customers ORDER BY id;
'''
hints = [
  "Find them with a SELECT first. There are two conditions, one for each of the other tables.",
  "`NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = customers.id)`, and the same for `reviews`. `id NOT IN (SELECT customer_id FROM …)` works as well.",
]
+++
**DELETE** removes rows from a table:

```sql
DELETE FROM reviews
WHERE id = 20;

SELECT id, product_id, rating, comment FROM reviews;
```

There's no column list, because a DELETE removes whole rows. To clear one
value and keep the row, UPDATE that column to NULL instead.

The WHERE works just as it does in a SELECT, and the advice from the last
lesson goes double here: run the WHERE as a SELECT first, and look at what
it finds. An UPDATE with the wrong WHERE leaves wrong values, which you
can sometimes put right. A DELETE with the wrong WHERE leaves nothing.

```sql
SELECT * FROM reviews WHERE rating <= 2;

DELETE FROM reviews WHERE rating <= 2;
```

## Deleting with a subquery

The WHERE can look at another table through a subquery. Here the shop
stops selling the French Press (product 11), and takes its reviews down
with it:

```sql
UPDATE products SET discontinued = 1 WHERE id = 11;

DELETE FROM reviews
WHERE product_id IN (SELECT id FROM products WHERE discontinued = 1);
```

EXISTS and NOT EXISTS work too, and read well when the question is "does a
matching row exist?".

## Deleting every row

Leave the WHERE off, and every row goes. The table itself stays, empty:

```sql
DELETE FROM reviews;

SELECT count(*) FROM reviews;
```

(**⟲ Reset the shop** brings the reviews back.)

> **Dialects.** Postgres and MySQL also have `TRUNCATE TABLE reviews`,
> which empties a table without visiting its rows. That's much faster on a
> big table, but it takes no WHERE. In MySQL a TRUNCATE can't be rolled
> back; in Postgres it can. SQLite has no TRUNCATE, but it notices a DELETE
> with no WHERE and empties the table in one go anyway.

## Rows that other rows point at

Deleting a row that other rows refer to leaves them pointing at nothing.
Delete customer 1, and her five orders still say `customer_id = 1`. With
foreign keys switched on (`PRAGMA foreign_keys = ON`, from the INSERT
lesson), SQLite refuses that DELETE instead, with `FOREIGN KEY constraint
failed`.

A reference can say what should happen instead, in the table's
definition:

```text
order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE
```

**ON DELETE CASCADE** deletes an order's items along with the order. `ON
DELETE SET NULL` keeps the referring rows and empties their reference. The
default, `NO ACTION`, refuses the delete, so you delete the referring rows
first, as the third exercise does. In SQLite all of this happens only with
foreign keys on; Postgres and MySQL always enforce them.
