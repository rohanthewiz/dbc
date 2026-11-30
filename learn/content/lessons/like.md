+++
title = "Matching text with LIKE"
summary = "Find text by a pattern: starts with, ends with, contains."

[[exercise]]
prompt = "Show the `first_name` and `last_name` of every customer whose last name starts with `M`."
solution = "SELECT first_name, last_name FROM customers WHERE last_name LIKE 'M%'"
hints = [
  "`%` stands for any run of characters, so `M` followed by `%` is anything that starts with M.",
  "`WHERE last_name LIKE 'M%'`",
]

[[exercise]]
prompt = """
List the `id`, `rating` and `comment` of every review whose comment
contains the word `good`, written in any case.
"""
solution = "SELECT id, rating, comment FROM reviews WHERE comment LIKE '%good%'"
hints = [
  "Put `%` on both sides to find the word anywhere in the comment.",
  "SQLite's LIKE ignores case, so one pattern finds `good` and `Good`.",
  "`WHERE comment LIKE '%good%'`",
]

[[exercise]]
prompt = """
Show the `first_name` and `last_name` of every customer whose first name
is exactly five letters long. Use LIKE.
"""
solution = "SELECT first_name, last_name FROM customers WHERE first_name LIKE '_____'"
require = ["LIKE"]
hints = [
  "`_` matches exactly one character.",
  "Five letters is five underscores and no `%`: `LIKE '_____'`.",
]

[[exercise]]
prompt = """
Most customers' email addresses are their first name, a dot, their last
name, then `@` and the domain, all in lower case:
`ava.thompson@example.com`. Show the `first_name`, `last_name` and `email`
of every customer whose email follows that pattern.
"""
solution = "SELECT first_name, last_name, email FROM customers WHERE email LIKE first_name || '.' || last_name || '@%'"
hints = [
  "A pattern doesn't have to be written out: it can be built from the row's own columns with `||`.",
  "LIKE ignores case in SQLite, so `Ava` in the pattern matches `ava` in the email.",
  "`WHERE email LIKE first_name || '.' || last_name || '@%'`",
]
+++
`=` finds text that is exactly equal. **LIKE** finds text that matches a
*pattern*, in which two characters are wildcards:

| wildcard | matches |
|---|---|
| `%` | any run of characters, including none at all |
| `_` | exactly one character |

```sql
SELECT name FROM products WHERE name LIKE 'Espresso%';
```

`'Espresso%'` means *starts with Espresso*: it matches Espresso Roast and
Espresso Cups (set of 4). Move the `%` to ask something else:

- `'%Roast'` ends with Roast.
- `'%Green%'` contains Green anywhere, the very start or end included,
  since `%` can match nothing.
- `'C%e'` starts with C and ends with e.

```sql
SELECT name FROM products WHERE name LIKE '%Green%';
```

`_` is one character, no more and no fewer. Three underscores match any
text three characters long:

```sql
SELECT first_name FROM customers WHERE first_name LIKE '___';
```

That's Ava and Mia. **NOT LIKE** keeps the rows that don't match.

## Case

In SQLite, LIKE ignores the case of the letters A to Z, so `'%grey%'`
finds Earl Grey, and `country LIKE 'canada'` matches Canada where
`country = 'canada'` doesn't.

```sql
SELECT name FROM products WHERE name LIKE '%grey%';
```

Only the plain ASCII letters are folded: `'É' LIKE 'é'` is false.

> **Dialects.** Postgres' LIKE is case-sensitive, which is why Postgres
> also has **ILIKE**, the case-insensitive one. In MySQL, LIKE follows the
> column's collation, and the default collations ignore case. For a
> pattern that behaves the same everywhere, fold both sides yourself:
> `LOWER(name) LIKE '%grey%'`.

```pgsql
SELECT name FROM products WHERE name ILIKE '%grey%';
```

## A literal % or _

To match a real `%` or `_`, put an escape character in front of it, and
name that character with **ESCAPE**:

```sql
SELECT '50% off' LIKE '%\%%' ESCAPE '\'  AS has_percent,
       'avast'   LIKE 'ava_t'             AS underscore_wild,
       'avast'   LIKE 'ava\_t' ESCAPE '\' AS underscore_literal;
```

`'%\%%'` reads: anything, a real percent sign, anything. Without an
escape, the `_` in `'ava_t'` matches the `s` of avast. With one, only an
actual underscore does. This matters most when a pattern is built from
what someone typed into a search box: a search for `100%` or `first_name`
would otherwise be full of wildcards nobody meant.

> **Dialects.** Postgres and MySQL use `\` as the escape character even
> without an ESCAPE clause. SQLite has none until you name one.

## GLOB

SQLite has a second pattern operator, **GLOB**, with the wildcards of a
Unix shell: `*` for any run of characters, `?` for exactly one, and
`[abc]` for one character out of a set. Unlike LIKE, GLOB is
case-sensitive:

```sql
SELECT name FROM products WHERE name GLOB '*Grey*';
SELECT name FROM products WHERE name GLOB '*grey*';
```

The first finds Earl Grey, the second nothing. GLOB is SQLite's alone.
Postgres matches regular expressions with `~`, and MySQL with REGEXP.
