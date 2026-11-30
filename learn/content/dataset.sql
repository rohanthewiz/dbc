-- Bean & Leaf: a small coffee-and-tea shop that sells online. It is the
-- database every lesson of the course queries.
--
-- Shaped for teaching, not realism:
--   * small enough to read whole (the biggest table is order_items, 64 rows),
--     big enough that GROUP BY and joins say something;
--   * NULLs where lessons need them: customers without an email or a city,
--     orders not shipped yet, reviews with a rating but no comment;
--   * rows that are missing on purpose: customers with no orders, products
--     never ordered or never reviewed (LEFT JOIN, NOT EXISTS);
--   * self references: employees.manager_id (an org chart four levels deep)
--     and customers.referred_by (a referral chain) for self joins and
--     recursive CTEs;
--   * prices in quarters (12.50, 13.75), so every SUM of them is exact in
--     binary floating point and no answer turns on 0.1 + 0.2;
--   * order_items.unit_price is the price paid, which is not always the
--     list price (a sale, Black Friday), so "revenue" has one right column.
--
-- Dates are ISO-8601 TEXT, as SQLite stores them: 'YYYY-MM-DD' and
-- 'YYYY-MM-DD HH:MM:SS'. They sort and compare correctly as text, and
-- SQLite's date functions read them.

CREATE TABLE categories (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE products (
  id           INTEGER PRIMARY KEY,
  name         TEXT    NOT NULL,
  category_id  INTEGER NOT NULL REFERENCES categories (id),
  price        REAL    NOT NULL CHECK (price > 0),
  stock        INTEGER NOT NULL DEFAULT 0,
  discontinued INTEGER NOT NULL DEFAULT 0 -- 0 or 1: SQLite has no BOOLEAN type
);

CREATE TABLE customers (
  id          INTEGER PRIMARY KEY,
  first_name  TEXT NOT NULL,
  last_name   TEXT NOT NULL,
  email       TEXT UNIQUE,
  city        TEXT,
  country     TEXT NOT NULL,
  joined_on   TEXT NOT NULL,
  referred_by INTEGER REFERENCES customers (id)
);

CREATE TABLE orders (
  id          INTEGER PRIMARY KEY,
  customer_id INTEGER NOT NULL REFERENCES customers (id),
  ordered_at  TEXT    NOT NULL,
  status      TEXT    NOT NULL CHECK (status IN ('placed', 'shipped', 'delivered', 'cancelled')),
  shipped_on  TEXT
);

CREATE TABLE order_items (
  order_id   INTEGER NOT NULL REFERENCES orders (id),
  product_id INTEGER NOT NULL REFERENCES products (id),
  quantity   INTEGER NOT NULL CHECK (quantity > 0),
  unit_price REAL    NOT NULL,
  PRIMARY KEY (order_id, product_id)
);

CREATE TABLE employees (
  id         INTEGER PRIMARY KEY,
  name       TEXT    NOT NULL,
  title      TEXT    NOT NULL,
  department TEXT    NOT NULL,
  manager_id INTEGER REFERENCES employees (id),
  hired_on   TEXT    NOT NULL,
  salary     INTEGER NOT NULL
);

CREATE TABLE reviews (
  id          INTEGER PRIMARY KEY,
  product_id  INTEGER NOT NULL REFERENCES products (id),
  customer_id INTEGER NOT NULL REFERENCES customers (id),
  rating      INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
  comment     TEXT,
  reviewed_on TEXT    NOT NULL
);

INSERT INTO categories (id, name) VALUES
  (1, 'Coffee beans'),
  (2, 'Tea'),
  (3, 'Brewing gear'),
  (4, 'Mugs & cups'),
  (5, 'Snacks');

INSERT INTO products (id, name, category_id, price, stock, discontinued) VALUES
  (1,  'House Blend',              1, 12.50, 40, 0),
  (2,  'Ethiopia Yirgacheffe',     1, 16.00, 25, 0),
  (3,  'Colombia Supremo',         1, 14.50, 30, 0),
  (4,  'Decaf Swiss Water',        1, 13.75, 12, 0),
  (5,  'Espresso Roast',           1, 15.25,  0, 0),
  (6,  'Earl Grey',                2,  8.50, 50, 0),
  (7,  'Sencha Green',             2,  9.75, 35, 0),
  (8,  'Chamomile',                2,  7.25, 20, 0),
  (9,  'Masala Chai',              2, 10.00, 15, 0),
  (10, 'Pour-Over Dripper',        3, 24.00, 10, 0),
  (11, 'French Press',             3, 32.50,  8, 0),
  (12, 'Burr Grinder',             3, 89.00,  4, 0),
  (13, 'Gooseneck Kettle',         3, 45.00,  6, 0),
  (14, 'Classic Mug',              4, 11.00, 60, 0),
  (15, 'Travel Tumbler',           4, 22.75, 18, 0),
  (16, 'Espresso Cups (set of 4)', 4, 19.50,  0, 1),
  (17, 'Almond Biscotti',          5,  5.25, 45, 0),
  (18, 'Dark Chocolate Bar',       5,  4.50, 70, 0),
  (19, 'Oolong Reserve',           2, 18.00,  9, 0),
  (20, 'Cold Brew Kit',            3, 38.00,  5, 0);

INSERT INTO customers (id, first_name, last_name, email, city, country, joined_on, referred_by) VALUES
  (1,  'Ava',      'Thompson', 'ava.thompson@example.com',    'Seattle',   'USA',     '2024-03-14', NULL),
  (2,  'Liam',     'Chen',     'liam.chen@example.com',       'Vancouver', 'Canada',  '2024-05-02', NULL),
  (3,  'Sofia',    'Rossi',    'sofia.rossi@example.com',     'Milan',     'Italy',   '2024-06-21', NULL),
  (4,  'Noah',     'Patel',    'noah.patel@example.com',      'London',    'UK',      '2024-08-09', 1),
  (5,  'Mia',      'Johnson',  NULL,                          'Seattle',   'USA',     '2024-09-30', 1),
  (6,  'Lucas',    'Weber',    'lucas.weber@example.com',     'Berlin',    'Germany', '2024-11-12', NULL),
  (7,  'Emma',     'Garcia',   'emma.garcia@example.com',     'Madrid',    'Spain',   '2025-01-05', 3),
  (8,  'Oliver',   'Smith',    'oliver.smith@example.com',    'London',    'UK',      '2025-01-19', 4),
  (9,  'Isabella', 'Martin',   'isabella.martin@example.com', 'Paris',     'France',  '2025-02-27', NULL),
  (10, 'Ethan',    'Brown',    NULL,                          NULL,        'USA',     '2025-03-08', NULL),
  (11, 'Chloe',    'Wilson',   'chloe.wilson@example.com',    'Toronto',   'Canada',  '2025-04-16', 2),
  (12, 'James',    'Taylor',   'james.taylor@example.com',    'Portland',  'USA',     '2025-06-01', 5),
  (13, 'Amelia',   'Clark',    'amelia.clark@example.com',    'Seattle',   'USA',     '2025-07-22', NULL),
  (14, 'Benjamin', 'Lee',      'ben.lee@example.com',         'Vancouver', 'Canada',  '2025-09-10', 11),
  (15, 'Harper',   'Davis',    'harper.davis@example.com',    NULL,        'UK',      '2025-11-03', NULL),
  (16, 'Henry',    'Moore',    'henry.moore@example.com',     'Portland',  'USA',     '2026-01-15', 12);

INSERT INTO orders (id, customer_id, ordered_at, status, shipped_on) VALUES
  (1,  1,  '2025-01-08 09:14:00', 'delivered', '2025-01-09'),
  (2,  2,  '2025-01-15 17:40:00', 'delivered', '2025-01-17'),
  (3,  3,  '2025-02-02 11:05:00', 'delivered', '2025-02-04'),
  (4,  1,  '2025-02-20 08:30:00', 'delivered', '2025-02-21'),
  (5,  4,  '2025-03-03 14:22:00', 'delivered', '2025-03-05'),
  (6,  5,  '2025-03-18 19:47:00', 'cancelled', NULL),
  (7,  7,  '2025-04-01 10:10:00', 'delivered', '2025-04-03'),
  (8,  6,  '2025-04-12 16:55:00', 'delivered', '2025-04-15'),
  (9,  8,  '2025-05-06 12:00:00', 'delivered', '2025-05-07'),
  (10, 2,  '2025-05-21 09:45:00', 'delivered', '2025-05-23'),
  (11, 9,  '2025-06-09 13:30:00', 'delivered', '2025-06-11'),
  (12, 3,  '2025-06-28 18:15:00', 'delivered', '2025-06-30'),
  (13, 11, '2025-07-14 07:50:00', 'delivered', '2025-07-15'),
  (14, 1,  '2025-08-02 20:05:00', 'delivered', '2025-08-04'),
  (15, 12, '2025-08-19 11:11:00', 'cancelled', NULL),
  (16, 5,  '2025-09-07 15:40:00', 'delivered', '2025-09-09'),
  (17, 13, '2025-09-25 10:25:00', 'delivered', '2025-09-26'),
  (18, 7,  '2025-10-11 09:00:00', 'delivered', '2025-10-14'),
  (19, 4,  '2025-10-30 17:35:00', 'delivered', '2025-11-01'),
  (20, 14, '2025-11-16 12:45:00', 'delivered', '2025-11-18'),
  (21, 2,  '2025-11-28 08:05:00', 'delivered', '2025-12-01'),
  (22, 9,  '2025-12-05 14:50:00', 'delivered', '2025-12-08'),
  (23, 1,  '2025-12-15 19:20:00', 'delivered', '2025-12-17'),
  (24, 8,  '2026-01-09 10:40:00', 'delivered', '2026-01-12'),
  (25, 12, '2026-02-14 09:30:00', 'delivered', '2026-02-16'),
  (26, 3,  '2026-03-03 13:15:00', 'delivered', '2026-03-05'),
  (27, 6,  '2026-04-18 11:50:00', 'cancelled', NULL),
  (28, 13, '2026-05-22 18:05:00', 'shipped',   '2026-05-24'),
  (29, 1,  '2026-06-10 08:20:00', 'shipped',   '2026-06-11'),
  (30, 11, '2026-06-12 15:35:00', 'placed',    NULL),
  (31, 14, '2026-06-14 10:00:00', 'placed',    NULL);

INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES
  (1,  1,  2, 12.50), (1,  14, 1, 11.00),
  (2,  6,  3,  8.50), (2,  17, 2,  5.25),
  (3,  2,  1, 16.00), (3,  10, 1, 24.00),
  (4,  1,  1, 12.50), (4,  18, 4,  4.50),
  (5,  3,  2, 14.50), (5,  11, 1, 32.50),
  (6,  12, 1, 89.00),
  (7,  7,  2,  9.75), (7,  8,  1,  7.25), (7,  17, 3,  5.25),
  (8,  5,  2, 15.25), (8,  13, 1, 45.00),
  (9,  6,  1,  8.50), (9,  9,  2, 10.00),
  (10, 1,  3, 12.50), (10, 15, 1, 22.75),
  (11, 2,  2, 16.00), (11, 16, 1, 19.50),
  (12, 4,  1, 13.75), (12, 18, 2,  4.50),
  (13, 9,  1, 10.00), (13, 14, 2, 11.00),
  (14, 12, 1, 85.00), (14, 3,  1, 14.50),
  (15, 10, 1, 24.00), (15, 2,  1, 16.00),
  (16, 1,  2, 12.50), (16, 6,  2,  8.50),
  (17, 11, 1, 32.50), (17, 3,  2, 14.50), (17, 17, 1,  5.25),
  (18, 7,  3,  9.75),
  (19, 5,  1, 15.25), (19, 14, 1, 11.00), (19, 18, 3,  4.50),
  (20, 13, 1, 45.00), (20, 2,  1, 16.00),
  (21, 12, 1, 79.00), (21, 1,  4, 11.25), (21, 15, 2, 20.50),
  (22, 9,  2, 10.00), (22, 8,  2,  7.25),
  (23, 16, 1, 19.50), (23, 4,  2, 13.75),
  (24, 3,  1, 14.50), (24, 17, 2,  5.25),
  (25, 10, 1, 24.00), (25, 1,  1, 12.50), (25, 18, 2,  4.50),
  (26, 2,  2, 16.00), (26, 6,  1,  8.50),
  (27, 15, 1, 22.75),
  (28, 11, 1, 32.50), (28, 7,  1,  9.75),
  (29, 1,  2, 12.50), (29, 5,  1, 15.25), (29, 14, 2, 11.00),
  (30, 9,  1, 10.00),
  (31, 13, 1, 45.00), (31, 17, 4,  5.25);

INSERT INTO employees (id, name, title, department, manager_id, hired_on, salary) VALUES
  (1,  'Grace Okafor',  'Founder & CEO',      'Management', NULL, '2019-04-01', 120000),
  (2,  'Daniel Kim',    'Head of Roasting',   'Roastery',   1,    '2019-09-15',  82000),
  (3,  'Priya Sharma',  'Head of Operations', 'Operations', 1,    '2020-02-10',  85000),
  (4,  'Tomas Alvarez', 'Roaster',            'Roastery',   2,    '2020-11-02',  54000),
  (5,  'Hannah Becker', 'Roaster',            'Roastery',   2,    '2022-03-21',  51000),
  (6,  'Marcus Reed',   'Fulfilment Lead',    'Operations', 3,    '2021-06-07',  58000),
  (7,  'Yuki Tanaka',   'Packer',             'Operations', 6,    '2023-01-16',  41000),
  (8,  'Sam Rivera',    'Packer',             'Operations', 6,    '2024-04-29',  39500),
  (9,  'Olivia Nguyen', 'Customer Support',   'Operations', 3,    '2022-08-01',  46000),
  (10, 'Leo Fischer',   'Marketing Manager',  'Marketing',  1,    '2023-05-08',  67000),
  (11, 'Zara Ahmed',    'Designer',           'Marketing',  10,   '2025-02-03',  52000);

INSERT INTO reviews (id, product_id, customer_id, rating, comment, reviewed_on) VALUES
  (1,  1,  1,  5, 'Smooth and chocolatey, my daily cup.',  '2025-01-20'),
  (2,  14, 1,  4, NULL,                                    '2025-01-20'),
  (3,  6,  2,  5, 'Proper bergamot, not perfume.',         '2025-01-25'),
  (4,  2,  3,  5, 'Bright and floral. Wonderful.',         '2025-02-10'),
  (5,  10, 3,  3, 'Works, but the plastic feels cheap.',   '2025-02-10'),
  (6,  3,  4,  4, 'Solid everyday coffee.',                '2025-03-12'),
  (7,  11, 4,  2, 'Mesh filter let grounds through.',      '2025-03-12'),
  (8,  7,  7,  4, NULL,                                    '2025-04-08'),
  (9,  17, 7,  5, 'Dangerously good with espresso.',       '2025-04-08'),
  (10, 5,  6,  5, 'Rich crema, low acidity.',              '2025-04-20'),
  (11, 13, 6,  4, 'Pours beautifully.',                    '2025-04-20'),
  (12, 9,  8,  3, 'A bit too sweet for me.',               '2025-05-12'),
  (13, 1,  2,  4, NULL,                                    '2025-05-30'),
  (14, 2,  9,  5, NULL,                                    '2025-06-15'),
  (15, 12, 1,  5, 'Consistent grind, worth every penny.',  '2025-08-10'),
  (16, 6,  5,  4, 'Good, but I steep it short.',           '2025-09-15'),
  (17, 11, 13, 4, NULL,                                    '2025-10-01'),
  (18, 7,  7,  5, 'Better on a second order.',             '2025-10-20'),
  (19, 15, 2,  4, 'Keeps coffee hot for hours.',           '2025-12-05'),
  (20, 4,  3,  2, 'Flat. Not for me.',                     '2025-07-05'),
  (21, 18, 4,  5, NULL,                                    '2025-11-05'),
  (22, 12, 2,  5, 'Black Friday steal.',                   '2025-12-04');
