+++
title = "Joining a table to itself"
summary = "Give one table two aliases to match its rows with each other: employees with their managers."

[[exercise]]
prompt = """
For every customer who was referred by another customer, show their
`first_name` and `last_name`, then the `first_name` and `last_name` of the
customer who referred them.
"""
solution = '''
SELECT c.first_name, c.last_name, r.first_name, r.last_name
FROM customers c
JOIN customers r ON r.id = c.referred_by
'''
hints = [
  "`referred_by` holds the `id` of another row of `customers`. Join `customers` to itself, with one alias for each role.",
  "`FROM customers c JOIN customers r ON r.id = c.referred_by`: `c` is the customer, `r` the one who referred them.",
]

[[exercise]]
prompt = """
For each employee who manages anyone, show their `name` and the number of
people who report to them directly. Most reports first, ties by name.
"""
solution = '''
SELECT m.name, count(*) AS reports
FROM employees e
JOIN employees m ON m.id = e.manager_id
GROUP BY m.id, m.name
ORDER BY reports DESC, m.name
'''
ordered = true
hints = [
  "Join each employee `e` to their manager `m`, as in the lesson. Each joined row is one person reporting to `m`.",
  "GROUP BY the manager and `count(*)`.",
  "`ORDER BY count(*) DESC, m.name`",
]

[[exercise]]
prompt = """
Find the customers who were referred by someone living in a different city.
Show the customer's `first_name` and `city`, then the referrer's
`first_name` and `city`.
"""
solution = '''
SELECT c.first_name, c.city, r.first_name, r.city
FROM customers c
JOIN customers r ON r.id = c.referred_by
WHERE c.city <> r.city
'''
hints = [
  "Join customers to their referrers as in the first exercise.",
  "Then WHERE compares a column of one alias with the same column of the other: `c.city <> r.city`.",
]

[[exercise]]
prompt = """
For every employee, show their `name`, their `department`, and how many
*other* employees work in the same department. Someone alone in their
department must show `0`.
"""
solution = '''
SELECT e.name, e.department, count(o.id) AS colleagues
FROM employees e
LEFT JOIN employees o ON o.department = e.department AND o.id <> e.id
GROUP BY e.id, e.name, e.department
'''
hints = [
  "Join `employees` to itself on the department, not on a key: `ON o.department = e.department`.",
  "That pairs everyone with themselves too. Add `AND o.id <> e.id` to the ON.",
  "Grace is alone in Management, so use LEFT JOIN, and count `o.id` rather than rows.",
]
+++
`employees.manager_id` holds the `id` of another employee: the person's
manager. The manager is in the same table, so to show their name you join
`employees` to itself. Give the table two aliases, one per role, and treat
them as two tables that happen to hold the same rows:

```sql
SELECT e.name, e.title, m.name AS manager
FROM employees e
JOIN employees m ON m.id = e.manager_id;
```

`e` is the employee and `m` their manager. The ON reads like any other
join: the manager is the row whose `id` is the employee's `manager_id`. The
aliases aren't optional here. With the same table in the query twice, they
are the only way to say which copy a column comes from.

That gives ten rows, not eleven. Grace Okafor, the founder, has no manager
(her `manager_id` is NULL), so the inner join drops her. A LEFT JOIN keeps
her, with NULL for the manager:

```sql
SELECT e.name, e.title, m.name AS manager
FROM employees e
LEFT JOIN employees m ON m.id = e.manager_id;
```

## Climbing further

Each join climbs one level of the org chart. A third copy of the table
gives the manager's manager:

```sql
SELECT e.name, m.name AS manager, mm.name AS managers_manager
FROM employees e
LEFT JOIN employees m ON m.id = e.manager_id
LEFT JOIN employees mm ON mm.id = m.manager_id;
```

Yuki Tanaka reports to Marcus Reed, who reports to Priya Sharma, who
reports to Grace: the chart is four levels deep. A fixed number of joins
climbs a fixed number of levels. To follow a chain however long it is,
you'll want a recursive CTE, later in the course.

## Comparing a row with its partner

Once the two rows are side by side, you can compare them. How much less
than their manager does each employee earn?

```sql
SELECT e.name, e.salary, m.name AS manager, m.salary - e.salary AS gap
FROM employees e
JOIN employees m ON m.id = e.manager_id
ORDER BY gap DESC;
```

## Referrals

`customers.referred_by` works the same way: it holds the `id` of the
customer who referred this one.

```sql
SELECT c.first_name, c.last_name, r.first_name AS referred_by
FROM customers c
LEFT JOIN customers r ON r.id = c.referred_by;
```

Ava referred Noah, who referred Oliver. Referrals chain like the org chart
does.

## Pairs

Join a table to itself on something other than a key, and you get pairs.
Which customers live in the same city?

```sql
SELECT a.city, a.first_name, b.first_name
FROM customers a
JOIN customers b ON b.city = a.city AND b.id > a.id;
```

The `b.id > a.id` matters. Without it every customer is paired with
themselves (Ava with Ava), and every pair comes twice (Ava with Mia, then
Mia with Ava). Asking for the second id to be bigger keeps each pair once.
The customers with no city pair with nobody, since `NULL = NULL` is not
true.

## CROSS JOIN

**CROSS JOIN** has no ON: it pairs every row of one table with every row of
the other. That's rarely what you want from two big tables, but it's the
right tool for "every combination". Every mug with every snack, as a gift
bundle:

```sql
SELECT m.name AS mug, s.name AS snack, m.price + s.price AS bundle_price
FROM products m
CROSS JOIN products s
WHERE m.category_id = 4 AND s.category_id = 5;
```

Three mugs times two snacks is six bundles. A cross join's row count is
the two counts multiplied, so check them before you run one on large
tables.
