+++
title = "Transactions"
summary = "Group changes so that they all happen, or none of them do."

[[exercise]]
prompt = """
Three tins shelved as Sencha Green (product 7) turn out to be Oolong
Reserve (product 19). In one transaction, take 3 off Sencha Green's
`stock` and add 3 to Oolong Reserve's, then commit.
"""
solution = '''
BEGIN;
UPDATE products SET stock = stock - 3 WHERE id = 7;
UPDATE products SET stock = stock + 3 WHERE id = 19;
COMMIT
'''
require = ["BEGIN", "COMMIT"]
verify = '''
SELECT id, stock FROM products ORDER BY id;
'''
hints = [
  "BEGIN starts the transaction, and COMMIT ends it, keeping the changes.",
  "Between them go two UPDATEs: `stock = stock - 3` for one product and `stock = stock + 3` for the other.",
]

[[exercise]]
prompt = """
Place an order, all in one transaction. It's order 32, for customer 16,
placed at `2026-06-20 10:00:00`, with the status `placed` and no
`shipped_on`. On it go 2 Classic Mugs (product 14) at 11.00 each, and those
2 mugs come off the product's `stock`. Commit at the end.
"""
solution = '''
BEGIN;
INSERT INTO orders (id, customer_id, ordered_at, status)
VALUES (32, 16, '2026-06-20 10:00:00', 'placed');
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
VALUES (32, 14, 2, 11.00);
UPDATE products SET stock = stock - 2 WHERE id = 14;
COMMIT
'''
require = ["BEGIN", "COMMIT"]
verify = '''
SELECT id, customer_id, ordered_at, status, shipped_on FROM orders ORDER BY id;
SELECT order_id, product_id, quantity, unit_price FROM order_items ORDER BY order_id, product_id;
SELECT id, stock FROM products ORDER BY id;
'''
hints = [
  "Three changes go between BEGIN and COMMIT: a row in `orders`, a row in `order_items`, and an UPDATE of `products`.",
  "Leave `shipped_on` out of the INSERT into `orders`, and it gets NULL.",
]

[[exercise]]
prompt = """
In one transaction: mark order 30 as shipped (`status` `shipped`,
`shipped_on` `2026-06-15`); set a savepoint; mark order 31 as shipped the
same way; then roll back to the savepoint, since order 31 hasn't left after
all, and commit. Only order 30 should end up shipped.
"""
solution = '''
BEGIN;
UPDATE orders SET status = 'shipped', shipped_on = '2026-06-15' WHERE id = 30;
SAVEPOINT before_31;
UPDATE orders SET status = 'shipped', shipped_on = '2026-06-15' WHERE id = 31;
ROLLBACK TO before_31;
COMMIT
'''
require = ["BEGIN", "SAVEPOINT", "ROLLBACK", "COMMIT"]
verify = '''
SELECT id, status, shipped_on FROM orders ORDER BY id;
'''
hints = [
  "`SAVEPOINT name` marks a point. `ROLLBACK TO name` undoes everything after it, and nothing before.",
  "BEGIN, the first UPDATE, `SAVEPOINT before_31`, the second UPDATE, `ROLLBACK TO before_31`, then COMMIT.",
]
+++
Every change you've made so far was a transaction of its own. SQLite
started one when the statement began, and committed it when the statement
finished: that's **autocommit**. It's why one statement is all or nothing:
an UPDATE of twenty rows that fails on the twelfth changes none of them.

Some changes take several statements, though, and only make sense
together. Five bags shelved as House Blend turn out to be Colombia
Supremo, and moving them takes two UPDATEs:

```sql
UPDATE products SET stock = stock - 5 WHERE id = 1;
UPDATE products SET stock = stock + 5 WHERE id = 3;
```

If the first one runs and the second doesn't (an error, a crash, a power
cut in between), five bags have vanished from the books.

## BEGIN and COMMIT

**BEGIN** starts a transaction that lasts until you end it. **COMMIT** ends
it and makes all its changes permanent, at once:

```sql
BEGIN;
UPDATE products SET stock = stock - 5 WHERE id = 1;
UPDATE products SET stock = stock + 5 WHERE id = 3;
COMMIT;
```

Until the COMMIT, only your own session sees the changes. Every other
session sees the shop as it was, and if the connection drops or the
machine crashes before the COMMIT, it's as if the transaction never
began. That's **atomicity**: both updates, or neither.

## ROLLBACK

**ROLLBACK** ends a transaction the other way: every change since BEGIN is
undone. It's the undo the UPDATE and DELETE lessons wished they had:

```sql
BEGIN;
DELETE FROM reviews;
SELECT count(*) FROM reviews;
ROLLBACK;
SELECT count(*) FROM reviews;
```

Inside the transaction the reviews are gone, and the first count is 0.
After the ROLLBACK all 22 are back. ▶ Try runs the whole example, each
result in a tab of its own. To take it a step at a time, ⤓ Insert it into
the editor and press Ctrl+Enter on one line after another. That's a good
habit for any risky change: BEGIN, make the change, SELECT to check it,
then COMMIT or ROLLBACK.

When a statement inside a transaction fails (it breaks a constraint,
say), SQLite undoes just that statement and leaves the transaction open.
It's up to you to fix the mistake and carry on, or to ROLLBACK.

> **Dialects.** `START TRANSACTION` is the standard spelling, and Postgres
> and MySQL take it as well as BEGIN. In Postgres a failed statement spoils
> the whole transaction: everything after it fails until you ROLLBACK.
> MySQL commits an open transaction by itself before any CREATE, ALTER or
> DROP, so DDL there can't be rolled back. In SQLite and Postgres it can.

## Savepoints

A **SAVEPOINT** marks a point inside a transaction that you can roll back
to without losing what came before it:

```sql
BEGIN;
UPDATE products SET price = price + 1 WHERE category_id = 1;
SAVEPOINT tea;
UPDATE products SET price = price + 1 WHERE category_id = 2;
ROLLBACK TO tea;
COMMIT;

SELECT id, category_id, price FROM products WHERE category_id IN (1, 2);
```

The coffee went up, and the tea didn't. **ROLLBACK TO tea** undoes what
came after the savepoint and keeps the transaction going, savepoint and
all, so you could roll back to it again. **RELEASE tea** forgets the
savepoint and keeps its changes, which are then committed (or not) with
the rest of the transaction. Savepoints nest, which lets code that runs
inside someone else's transaction undo just its own part.

In SQLite, a SAVEPOINT outside any transaction starts one, and releasing
that outermost savepoint commits it.

## Transactions in dbc

dbc web keeps each query tab on one database session, so a transaction you
BEGIN in a tab stays open across runs until you COMMIT or ROLLBACK, as it
would in a terminal client. While a tab's session may be holding something
like that, the top bar shows a **session state** badge. It errs on the
side of caution: any statement that isn't a plain read raises it, and it
stays up until the session is replaced. Switching the tab to another
connection closes the session, and rolls back anything left open.

A transaction that has changed something also holds SQLite's write lock,
so no other session can write until it ends. That includes **⟲ Reset the
shop**, which fails while such a transaction is open. Finish what you
BEGIN.

> **Tip.** Other engines lock less. Postgres and MySQL lock only the rows
> a transaction changes, and let you choose an *isolation level*: how much
> of other transactions' work yours can see while it runs. SQLite locks
> the whole database for writing, which keeps things simple for a database
> one application uses at a time.
