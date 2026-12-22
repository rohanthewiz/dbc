+++
title = "Dates and times"
summary = "Pick dates apart, move them, and count the days between them."

[[exercise]]
prompt = """
For each month that has orders, show the month as `YYYY-MM` (`2025-01`) and
the number of orders placed in it, earliest month first.
"""
solution = '''
SELECT strftime('%Y-%m', ordered_at) AS month, COUNT(*) AS orders
FROM orders
GROUP BY month
ORDER BY month
'''
ordered = true
hints = [
  "`strftime('%Y-%m', ordered_at)` turns a date into its year and month.",
  "GROUP BY that expression (or its alias), and COUNT the rows.",
  "Text in `YYYY-MM` form sorts in time order, so `ORDER BY month` is earliest first.",
]

[[exercise]]
prompt = """
List the `id` and `ordered_at` of every order placed on a Saturday or a
Sunday.
"""
solution = '''
SELECT id, ordered_at
FROM orders
WHERE strftime('%w', ordered_at) IN ('0', '6')
'''
hints = [
  "`strftime('%w', …)` gives the day of the week: 0 for Sunday through 6 for Saturday.",
  "What strftime returns is text, so compare it with text: `'0'`, not `0`.",
  "`WHERE strftime('%w', ordered_at) IN ('0', '6')`",
]

[[exercise]]
prompt = """
Every new customer gets a voucher that runs until the last day of the month
after the one they joined in: Ava Thompson joined on 2024-03-14, so hers
runs until 2024-04-30. Show each customer's `id`, `joined_on`, and the
date their voucher runs until, as `YYYY-MM-DD`.
"""
solution = '''
SELECT id, joined_on,
  date(joined_on, 'start of month', '+2 months', '-1 day') AS voucher_until
FROM customers
'''
hints = [
  "`date()` takes modifiers after the date, applied left to right.",
  "`'start of month'` moves to the 1st. From there, the last day of next month is the day before the 1st of the month after it.",
  "`date(joined_on, 'start of month', '+2 months', '-1 day')`",
]

[[exercise]]
prompt = """
For every order that has shipped, show its `id` and how many days it took
to ship, counted in calendar days from the day it was placed to
`shipped_on`, whatever the time of day. Order 1 was placed on 2025-01-08
and shipped on 2025-01-09, so it took 1 day.
"""
solution = '''
SELECT id, julianday(shipped_on) - julianday(date(ordered_at)) AS days_to_ship
FROM orders
WHERE shipped_on IS NOT NULL
'''
hints = [
  "Subtracting two `julianday()` values gives the days between them.",
  "`ordered_at` has a time and `shipped_on` doesn't, so a plain subtraction gives part-days like 0.615. Take the time off with `date(ordered_at)` first.",
  "`julianday(shipped_on) - julianday(date(ordered_at))`, for the orders `WHERE shipped_on IS NOT NULL`.",
]
+++
SQLite has no date type. The shop keeps its dates as **text** in the ISO
8601 form: `'2025-01-08'` for a date, `'2025-01-08 09:14:00'` for a date
and time. That sounds crude, but it works well, because the form puts the
biggest unit first and pads every part to a fixed width. So text order is
time order, and comparing dates is comparing text:

```sql
SELECT id, ordered_at
FROM orders
WHERE ordered_at >= '2025-06-01' AND ordered_at < '2025-07-01'
ORDER BY ordered_at;
```

Notice the `< '2025-07-01'`. It's tempting to write `<= '2025-06-30'`, but
an order at `'2025-06-30 18:00:00'` is *greater* than `'2025-06-30'` as
text, so it would be left out. With a time in the column, compare with the
start of the next day. (`BETWEEN … AND '2025-06-30'` has the same trap.)

```sql
SELECT '2025-06-30 18:00:00' <= '2025-06-30' AS included;
```

## Taking dates apart

`date()`, `time()` and `datetime()` read a date and give it back in a
standard form. `date()` keeps only the date, which is how you drop the
time of day:

```sql
SELECT ordered_at, date(ordered_at) AS day, time(ordered_at) AS at
FROM orders;
```

`strftime(format, date)` writes a date in any format you like. The codes
you will use most:

| code | gives | for 2025-01-08 09:14:00 |
|---|---|---|
| `%Y` | year | `2025` |
| `%m` | month, 01–12 | `01` |
| `%d` | day of the month | `08` |
| `%H:%M` | hour and minute | `09:14` |
| `%w` | day of the week, 0 = Sunday | `3` |
| `%j` | day of the year | `008` |

`'%Y-%m'` is the year and month, which makes grouping by month easy:

```sql
SELECT strftime('%Y-%m', o.ordered_at) AS month,
  SUM(oi.quantity * oi.unit_price) AS revenue
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
WHERE o.status <> 'cancelled'
GROUP BY month
ORDER BY month;
```

strftime always returns **text**. `strftime('%Y', ordered_at) = 2025` is
never true, because the text `'2025'` and the number 2025 are different
values. Compare with `'2025'`, or CAST the text to an integer.

## Moving dates: modifiers

The date functions take **modifiers** after the date, applied left to
right:

```sql
SELECT date('2025-06-14', '+7 days') AS week_later,
  date('2025-06-14', '-1 month') AS month_before,
  date('2025-06-14', 'start of month') AS first_of_month,
  date('2025-06-14', 'start of month', '+1 month', '-1 day') AS last_of_month,
  date('2025-06-14', 'weekday 0') AS next_sunday,
  datetime('2025-06-14 09:00:00', '+90 minutes') AS later_that_morning;
```

`'weekday N'` moves forward to the next day with that weekday number (or
stays put if it's already that day). Chaining is how you find the last day
of a month: go to the start of the month, add a month, step back a day.

One surprise: `date('2025-01-31', '+1 month')` is `2025-03-03`. SQLite
moves to February 31st, which doesn't exist, and rolls over into March.
Going via `'start of month'` avoids that. So does the modifier `'floor'`
(SQLite 3.46 and later), which stops at the last day of the month instead:
`date('2025-01-31', '+1 month', 'floor')` is `2025-02-28`.

`'now'` is today, in UTC (add the `'localtime'` modifier for your own
clock):

```sql
SELECT date('now') AS today, datetime('now', 'localtime') AS here_and_now;
```

The answer changes every day, which is why no exercise here uses it.
Real reports do, and when you test one, pin the date: write `'2026-06-30'`
where the query will say `'now'`.

## Days between: julianday

`julianday()` turns a date into a number of days (since a starting point
long ago, in 4714 BC). Subtract two of them and you get the days between,
with any part of a day as a fraction:

```sql
SELECT id, ordered_at, shipped_on,
  julianday(shipped_on) - julianday(ordered_at) AS days
FROM orders
WHERE shipped_on IS NOT NULL;
```

Order 1 was placed at 09:14 on the 8th and shipped on the 9th, but the
answer is 0.615 days, not 1. `shipped_on` has no time, so it means
midnight at the start of the 9th. When you mean calendar days, take the
time off first with `date(ordered_at)`. Multiply a difference by 24 for
hours.

`unixepoch()` does the same in whole seconds since 1970-01-01, which is
how many other systems store time:

```sql
SELECT id, unixepoch(ordered_at) AS epoch,
  datetime(unixepoch(ordered_at), 'unixepoch') AS and_back
FROM orders;
```

> **Dialects.** Postgres and MySQL have real date types: `DATE` and
> `TIMESTAMP` (Postgres) or `DATETIME` (MySQL). Postgres takes dates apart
> with `EXTRACT(YEAR FROM ordered_at)`, cuts them down with
> `date_trunc('month', ordered_at)`, formats with
> `to_char(ordered_at, 'YYYY-MM')`, and moves them with intervals:
> `ordered_at + INTERVAL '7 days'`. Subtracting one DATE from another gives
> whole days. MySQL formats with `DATE_FORMAT(ordered_at, '%Y-%m')`, moves
> with `DATE_ADD(ordered_at, INTERVAL 7 DAY)`, and counts days with
> `DATEDIFF(shipped_on, ordered_at)`, which ignores the time. Today is
> `CURRENT_DATE` in both.
