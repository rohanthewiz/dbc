+++
title = "Welcome to Bean & Leaf"
summary = "How the course works, and the shop you will be querying."

[[exercise]]
prompt = "Run the query that shows every row and every column of the `products` table."
solution = "SELECT * FROM products"
hints = [
  "`SELECT *` means every column; `FROM products` names the table.",
  "Type `SELECT * FROM products` and press Ctrl+Enter to run it, then ✓ Check.",
]
+++
This course teaches SQL by having you write it. Every lesson explains one
idea with examples, then gives you exercises to solve against a real
database. You write your answers in dbc's editor, the same one you would
use on any database.

## How it works

1. Each exercise has an **✎ Open in editor** button. It switches to the
   **Learn SQL** query tab, on the `learn-sql` connection, and puts the
   exercise there as a comment.
2. Write your query under the comment. Press **Ctrl+Enter** (or ▶ Run) to
   run it, and look at the result in the grid as usual.
3. When you think you have it, press **✓ Check**. dbc runs your SQL against
   a fresh copy of the shop, compares the result with the expected one,
   and tells you what (if anything) is different.

Stuck? **Hint** reveals hints one at a time, and **Expected result** shows
the rows you are aiming for. **Show solution** is there when you want it.

Every SQL example in a lesson has **▶ Try**, which runs it in the Learn
SQL tab and leaves your editor as it is, and **⤓ Insert**, which puts it in
the editor for you to change. Change the examples and see what happens:
experimenting is the fastest way to learn. If you break the shop (drop a table, delete
every row), **⟲ Reset the shop** at the bottom of the pane puts it back.
A check always starts from a fresh shop anyway, so nothing you do while
experimenting can make a correct answer fail.

## The shop

Bean & Leaf sells coffee, tea and brewing gear online. Its database has
seven tables:

| table | one row per… | notable columns |
|---|---|---|
| `categories` | product category | `name` |
| `products` | thing for sale | `name`, `category_id`, `price`, `stock`, `discontinued` |
| `customers` | customer | `first_name`, `last_name`, `email`, `city`, `country`, `joined_on`, `referred_by` |
| `orders` | order placed | `customer_id`, `ordered_at`, `status`, `shipped_on` |
| `order_items` | product on an order | `order_id`, `product_id`, `quantity`, `unit_price` |
| `employees` | person working there | `name`, `title`, `department`, `manager_id`, `salary` |
| `reviews` | product review | `product_id`, `customer_id`, `rating`, `comment` |

The sidebar lists them too. Click a table there to preview its rows.

This one shows every category:

```sql
SELECT * FROM categories;
```

> **The engine.** The shop runs on SQLite. Almost everything in this course
> is standard SQL and works the same in Postgres and MySQL. Where an engine
> differs, a note like this one says how.
