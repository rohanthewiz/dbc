+++
title = "Choosing columns with SELECT"
summary = "Ask for just the columns you need, in the order you want."

[[exercise]]
prompt = "List every product's `name` and `price`, in that order."
solution = "SELECT name, price FROM products"
hints = [
  "Name the columns after SELECT, separated by a comma.",
  "`SELECT name, price FROM products`",
]

[[exercise]]
prompt = "Show each customer's `last_name`, then their `first_name`, then their `country`."
solution = "SELECT last_name, first_name, country FROM customers"
hints = [
  "The columns come back in the order you list them, whatever order the table has them in.",
  "`SELECT last_name, first_name, country FROM customers`",
]

[[exercise]]
prompt = "Show the `name`, `title` and `salary` of every employee."
solution = "SELECT name, title, salary FROM employees"
hints = [
  "The table is `employees`. Name its three columns, separated by commas.",
  "`SELECT name, title, salary FROM employees`",
]
+++
A query starts with **SELECT**, says which columns it wants, then says
**FROM** which table:

```sql
SELECT name, price
FROM products;
```

The result has exactly the columns you asked for, in the order you listed
them. Line breaks and indentation don't matter to SQL. Write the query on
one line or several, whichever reads better.

`SELECT *` asks for every column. It's handy for a first look at a table,
but in real code, name the columns: the query says what it depends on, and
it doesn't change shape when someone adds a column to the table.

## Keywords and names

SQL keywords (`SELECT`, `FROM`) are not case-sensitive: `select`, `Select`
and `SELECT` are the same. The convention, which this course follows, is
keywords in capitals and names in lower case, so the two stand apart.

The semicolon ends a statement. dbc's editor runs the statement under the
caret, so with several queries in the editor, the semicolons tell it where
one ends and the next begins.

```sql
SELECT first_name, last_name FROM customers;
SELECT name FROM categories;
```

Put the caret in either one and press Ctrl+Enter to run just that one.
**Ctrl+Shift+Enter** runs them all, each into a result tab of its own.

> **Comments.** `--` starts a comment that runs to the end of the line, and
> `/* … */` can span lines. The exercise prompts in the editor are
> comments, so they never get in the way of running your query.
