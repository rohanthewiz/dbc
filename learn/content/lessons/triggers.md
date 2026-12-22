+++
title = "Triggers"
summary = "Have the database run SQL of yours whenever a table's rows change."

[[exercise]]
prompt = """
The owner wants a record of every price change. The editor creates the table
`price_changes` for you. Write a trigger (name it what you like) that adds a
row to it after a product's `price` is updated, with the product's id, the
old price and the new one. An UPDATE that leaves the price as it was must
add nothing. ✓ Check updates some prices itself and then reads
`price_changes`, so leave any test UPDATEs of your own out of the answer.
"""
starter = '''
CREATE TABLE price_changes (
  product_id INTEGER NOT NULL,
  old_price  REAL    NOT NULL,
  new_price  REAL    NOT NULL
);

-- your CREATE TRIGGER goes here
'''
solution = '''
CREATE TABLE price_changes (
  product_id INTEGER NOT NULL,
  old_price  REAL    NOT NULL,
  new_price  REAL    NOT NULL
);

CREATE TRIGGER log_price_change
AFTER UPDATE OF price ON products
WHEN NEW.price <> OLD.price
BEGIN
  INSERT INTO price_changes (product_id, old_price, new_price)
  VALUES (NEW.id, OLD.price, NEW.price);
END
'''
require = ["CREATE TRIGGER"]
verify = '''
UPDATE products SET price = 13.50 WHERE id = 1 RETURNING id, price;
UPDATE products SET price = price WHERE id = 2 RETURNING id, price;
UPDATE products SET stock = 99 WHERE id = 3 RETURNING id, stock;
SELECT product_id, old_price, new_price FROM price_changes ORDER BY product_id, new_price;
'''
hints = [
  "It runs after an update of one column: `AFTER UPDATE OF price ON products`.",
  "`OLD.price` and `NEW.price` are the row's price before and after. A `WHEN NEW.price <> OLD.price` line skips the updates that change nothing.",
  "Between BEGIN and END goes `INSERT INTO price_changes (product_id, old_price, new_price) VALUES (NEW.id, OLD.price, NEW.price);`, semicolon included.",
]

[[exercise]]
prompt = """
Make the stock look after itself. Write a trigger that, whenever a row is
added to `order_items`, takes its `quantity` off that product's `stock`.
✓ Check adds some order items itself and then looks at the stock, so leave
any test INSERTs of your own out of the answer.
"""
solution = '''
CREATE TRIGGER take_from_stock
AFTER INSERT ON order_items
BEGIN
  UPDATE products
  SET stock = stock - NEW.quantity
  WHERE id = NEW.product_id;
END
'''
require = ["CREATE TRIGGER"]
verify = '''
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
VALUES (30, 14, 3, 11.00), (30, 6, 2, 8.50)
RETURNING order_id, product_id, quantity;
SELECT id, stock FROM products ORDER BY id;
'''
hints = [
  "The event is `AFTER INSERT ON order_items`, and `NEW` is the row that was added.",
  "The body is an UPDATE of `products`, for the one product on the new row: `WHERE id = NEW.product_id`.",
  "`UPDATE products SET stock = stock - NEW.quantity WHERE id = NEW.product_id;` between BEGIN and END.",
]

[[exercise]]
prompt = """
Create a view `open_orders` with the `id`, `customer_id` and `status` of
every order whose status is `placed` or `shipped`. Then make its status
writable: write an INSTEAD OF trigger, so that an UPDATE of the view's
`status` changes the `status` of that order in `orders`. ✓ Check updates the
view itself, so leave any test UPDATEs of your own out of the answer.
"""
solution = '''
CREATE VIEW open_orders AS
SELECT id, customer_id, status
FROM orders
WHERE status IN ('placed', 'shipped');

CREATE TRIGGER open_orders_status
INSTEAD OF UPDATE OF status ON open_orders
BEGIN
  UPDATE orders SET status = NEW.status WHERE id = NEW.id;
END
'''
require = ["CREATE VIEW", "CREATE TRIGGER"]
verify = '''
SELECT id, customer_id, status FROM open_orders ORDER BY id;
UPDATE open_orders SET status = 'delivered' WHERE id = 28;
SELECT id, status FROM orders ORDER BY id;
SELECT id, customer_id, status FROM open_orders ORDER BY id;
'''
hints = [
  "Create the view first, as in the lesson on views.",
  "`INSTEAD OF UPDATE OF status ON open_orders` runs in place of the update the view can't do.",
  "The body does the real work on the table: `UPDATE orders SET status = NEW.status WHERE id = NEW.id;`",
]
+++
A **trigger** is SQL that the database runs by itself when rows of a table
are inserted, updated or deleted. You create it once, and from then on it
runs whoever makes the change, and from whatever program:

```sql
CREATE TABLE removed_reviews (review_id INTEGER, product_id INTEGER, rating INTEGER);

CREATE TRIGGER keep_removed_review
AFTER DELETE ON reviews
BEGIN
  INSERT INTO removed_reviews (review_id, product_id, rating)
  VALUES (OLD.id, OLD.product_id, OLD.rating);
END;

DELETE FROM reviews WHERE rating = 2;

SELECT * FROM removed_reviews;
```

The DELETE says nothing about `removed_reviews`, yet both deleted reviews
are recorded there.

## The parts

- **When.** `AFTER` the change, or `BEFORE` it.
- **What.** `INSERT`, `UPDATE` or `DELETE`, `ON` a table. `UPDATE OF price`
  narrows it to updates that set that column.
- **The body**, between `BEGIN` and `END`: one or more statements, each
  ended by a semicolon, the last one too. (This BEGIN has nothing to do with
  transactions.)

The trigger runs once for **each row** that changes. In the body, **NEW** is
the row as it is after the change, and **OLD** as it was before:

| event | `OLD` | `NEW` |
|---|---|---|
| INSERT | – | the row added |
| UPDATE | the row before | the row after |
| DELETE | the row removed | – |

## WHEN: only some rows

A **WHEN** condition decides, row by row, whether the body runs. Here the
shop notes each product that sells out:

```sql
CREATE TABLE sold_out (product_id INTEGER, name TEXT);

CREATE TRIGGER note_sold_out
AFTER UPDATE OF stock ON products
WHEN NEW.stock = 0 AND OLD.stock > 0
BEGIN
  INSERT INTO sold_out (product_id, name) VALUES (NEW.id, NEW.name);
END;

UPDATE products SET stock = 0 WHERE id IN (1, 2, 5);

SELECT * FROM sold_out;
```

Three rows were updated, and two were noted. Espresso Roast (product 5) had
none left to begin with, so its WHEN is false. `UPDATE OF stock` looks at
which column the UPDATE *sets*, not at whether the value changed, so testing
OLD against NEW is up to you. If the column can be NULL, test it with `NEW.city
IS NOT OLD.city`: `<>` is never true when either side is NULL, so it would miss
a city filled in for the first time.

## Refusing a change: RAISE

A trigger can also stop a change. `RAISE(ABORT, 'message')` undoes the
statement and reports your message as the error. That enforces rules a CHECK
can't, since a CHECK sees only the row as it will be, not as it was:

```sql
CREATE TRIGGER delivered_is_final
BEFORE UPDATE OF status ON orders
WHEN OLD.status = 'delivered' AND NEW.status <> 'delivered'
BEGIN
  SELECT RAISE(ABORT, 'a delivered order cannot change its status');
END;
```

```text
UPDATE orders SET status = 'placed' WHERE id = 1;
-- a delivered order cannot change its status
```

## Writing through a view: INSTEAD OF

A view in SQLite is read-only, because the database can't tell in general
which table a change belongs to. An **INSTEAD OF** trigger tells it. It runs
in place of the change:

```sql
CREATE VIEW customer_cities AS
SELECT id, first_name || ' ' || last_name AS name, city FROM customers;

CREATE TRIGGER move_customer
INSTEAD OF UPDATE OF city ON customer_cities
BEGIN
  UPDATE customers SET city = NEW.city WHERE id = NEW.id;
END;

UPDATE customer_cities SET city = 'Portland' WHERE name = 'Mia Johnson';

SELECT * FROM customer_cities WHERE id = 5;
```

## Looking after them

Triggers are in `sqlite_schema`, with `type = 'trigger'`, and `DROP TRIGGER`
removes one. Dropping a table drops its triggers with it.

```sql
CREATE TRIGGER short_lived AFTER INSERT ON reviews BEGIN SELECT 1; END;

SELECT name, tbl_name FROM sqlite_schema WHERE type = 'trigger';

DROP TRIGGER short_lived;
```

## Use them sparingly

A trigger's work belongs to the statement that set it off: if the trigger
fails, the statement is undone, and if the transaction rolls back, so is the
trigger's work. That makes triggers good at jobs that must never be
forgotten, such as a change log or a stored total that has to stay right.

The price is that they're out of sight. Someone reading `DELETE FROM
reviews` can't see that it also writes to another table, and a trigger that
sets off another is hard to follow. So when a constraint can enforce the
rule, use the constraint. When a query or a view can work the value out,
don't store it.

> **Dialects.** Postgres puts the body in a function (`CREATE FUNCTION …
> RETURNS trigger`) that the trigger then calls, and can also run a trigger
> once per statement. MySQL needs `FOR EACH ROW` before the body, and has
> neither WHEN (use an IF in the body) nor INSTEAD OF. It refuses a change
> with `SIGNAL SQLSTATE '45000'` where SQLite has RAISE.
