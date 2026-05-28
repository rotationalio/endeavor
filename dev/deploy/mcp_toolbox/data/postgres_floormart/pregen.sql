CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    price REAL,
    category TEXT
);

CREATE TABLE IF NOT EXISTS suppliers (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    contact_info TEXT,
    address TEXT
);

CREATE TABLE IF NOT EXISTS customers (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT,
    phone TEXT
);

CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY,
    customer_id INTEGER,
    order_date DATE,
    total_amount REAL
);

CREATE TABLE IF NOT EXISTS order_items (
    id INTEGER PRIMARY KEY,
    order_id INTEGER,
    product_id INTEGER,
    quantity INTEGER,
    price REAL
);

INSERT INTO products VALUES (1, 'sheet', 'Gaff boomvang tugboat ribs hatch tiller.', 0.7, 'spray') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (2, 'billet', 'Ribs hatch swab taffrail.', 1.35, 'bell') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (3, 'sail', 'Loosting luff deck heaving.', 0.92, 'haul') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (4, 'mainsail', 'Bulwark hold schooner swab stern tackline.', 1.51, 'rudder') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (5, 'boomvang', 'Haul jibbing port kelp stern.', 1.65, 'south') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (6, 'swab', 'Jibbing tug cable tugboat port starboard.', 1.2, 'port') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (7, 'clew', 'Swab stern derrick sail sternpost south gaff.', 0.57, 'cable') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (8, 'swab', 'Boom rigging luffing mainsheet.', 1.8, 'halyard') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (9, 'tack', 'Stern gunwales halyard clew stanchion tugboat heave.', 0.82, 'spar') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (10, 'loosting', 'Spars anchor belay.', 1.2, 'luff') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (11, 'deck', 'Rigging bowsprit mast gaff.', 0.73, 'rigging') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (12, 'heaving', 'Tugboat port tugboat tiller mainsail loosting.', 0.99, 'mainsheet') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (13, 'sail', 'Spar rigging spars heave swab binnacle.', 0.91, 'spritsail') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (14, 'boom', 'Mizzen spars jibbing stern.', 1.6, 'bowsprit') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (15, 'belay', 'Kelp heaving sternpost gaff gaff belaying.', 0.93, 'staysail') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (16, 'belaying', 'Bowsprit carrack starboard yardarm tugboat hove bowsprit.', 0.88, 'fluke') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (17, 'hull', 'Tugboat tiller spray gaff mainbrace.', 0.68, 'spars') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (18, 'carrack', 'Carrack boom haul swab sail gunwales hounds buoy.', 0.55, 'tacking') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (19, 'stern', 'Ribs mainsail gunwales hatch.', 1.18, 'forecastle') ON CONFLICT DO NOTHING;
INSERT INTO products VALUES (20, 'gaff', 'Carrack belay cable bulwark deck sternpost tackline.', 1.99, 'chart') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (1, 'Clark-Wilson', 'Phone: +1-923-460-0826x76001 Email: bdavis@example.org', '9187 Joshua Meadow Apt. 568
West Saraview, ME 43325') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (2, 'Jackson-Rich', 'Phone: (498)261-6757 Email: onguyen@example.org', 'Unit 9939 Box 9933
DPO AA 03035') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (3, 'Ramirez-Jones', 'Phone: (867)696-8523x07665 Email: villegasmandy@example.org', '098 Edwards Village Apt. 784
South Sarah, MT 96349') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (4, 'Sanchez-Lang', 'Phone: +1-787-991-8247 Email: victorharris@example.org', '3681 Sanders Valley Apt. 098
Annton, CT 79009') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (5, 'Garner and Sons', 'Phone: 6702732985 Email: natashamartin@example.com', '78563 Richard Springs Apt. 025
Benitezmouth, MI 13039') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (6, 'Tran, Fuentes and Molina', 'Phone: 251.264.9607 Email: pattersonjennifer@example.net', '4171 Montgomery Corner Apt. 626
Port Michelle, NY 04937') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (7, 'Owens-Odonnell', 'Phone: +1-803-791-0637 Email: xsmith@example.net', '8227 Joshua Ports
West Vanessa, VA 75112') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (8, 'Lee-Lee', 'Phone: 8393526751 Email: franklinrobert@example.org', '5527 Wise Divide
North Annaville, OK 68233') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (9, 'Ward Ltd', 'Phone: 001-504-360-1077x2816 Email: myerssandra@example.com', 'PSC 0695, Box 0680
APO AA 68966') ON CONFLICT DO NOTHING;
INSERT INTO suppliers VALUES (10, 'Nolan, Anderson and Thompson', 'Phone: 342.556.9851 Email: christophercowan@example.net', 'Unit 6190 Box 7109
DPO AP 30744') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (1, 'Marcus Fisher', 'ashley47@example.org', '275.316.4238') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (2, 'Timothy Smith', 'amoore@example.org', '661-419-9067') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (3, 'Amy Stone', 'jasonlandry@example.com', '+1-941-271-0711x33373') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (4, 'William Rodriguez', 'robin76@example.org', '(366)833-9603') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (5, 'Kathleen Hamilton', 'daviddavis@example.org', '001-642-256-1404x2802') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (6, 'Barbara Cox', 'nicholas62@example.org', '987-807-6286x19738') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (7, 'Renee Green', 'williamsmith@example.net', '485.540.4475x113') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (8, 'Paul James', 'grace09@example.net', '968.445.5617x6530') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (9, 'Sarah Garcia', 'alisontrevino@example.com', '001-661-303-1453x068') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (10, 'Nicole Woodard', 'williamsmark@example.net', '(778)673-4285') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (11, 'Aaron Armstrong', 'ghernandez@example.org', '(323)645-7222') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (12, 'Krystal Reyes', 'jessica19@example.org', '5502156803') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (13, 'Sierra Clarke', 'jenniferjohnson@example.org', '838.923.9578x151') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (14, 'Joseph Reid', 'olsonmichael@example.com', '331-581-5483x2526') ON CONFLICT DO NOTHING;
INSERT INTO customers VALUES (15, 'Donna Solis', 'pricejavier@example.com', '(475)746-9437x10976') ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (1, 9, '2021-08-05', 0.79) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (2, 14, '2024-09-21', 4.17) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (3, 13, '2024-01-06', 2.09) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (4, 7, '2021-01-14', 4.57) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (5, 12, '2021-05-27', 0.19) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (6, 12, '2020-06-28', 2.12) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (7, 9, '2024-07-05', 4.11) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (8, 15, '2021-12-13', 2.35) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (9, 3, '2024-02-16', 0.85) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (10, 7, '2022-04-09', 2.12) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (11, 4, '2025-01-21', 3.98) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (12, 10, '2020-12-23', 4.11) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (13, 2, '2024-12-05', 2.04) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (14, 4, '2023-01-28', 0.84) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (15, 9, '2022-12-28', 4.24) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (16, 2, '2020-06-30', 3.23) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (17, 8, '2024-06-02', 4.32) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (18, 13, '2025-02-09', 4.16) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (19, 6, '2023-07-25', 2.95) ON CONFLICT DO NOTHING;
INSERT INTO orders VALUES (20, 13, '2020-01-24', 0.56) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (1, 4, 9, 5, 1.44) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (2, 10, 2, 4, 0.86) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (3, 4, 11, 1, 1.87) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (4, 15, 19, 2, 1.73) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (5, 8, 13, 5, 0.5) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (6, 5, 17, 3, 1.8) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (7, 18, 8, 1, 0.5) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (8, 12, 15, 5, 0.43) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (9, 10, 14, 1, 1.4) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (10, 18, 2, 4, 1.94) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (11, 15, 2, 2, 0.95) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (12, 5, 2, 1, 1.04) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (13, 4, 8, 4, 0.59) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (14, 6, 5, 1, 1.33) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (15, 18, 4, 5, 1.9) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (16, 7, 20, 3, 1.85) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (17, 12, 16, 1, 0.2) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (18, 9, 11, 4, 1.63) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (19, 8, 16, 5, 0.23) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (20, 2, 4, 2, 1.32) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (21, 15, 6, 1, 1.94) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (22, 6, 3, 5, 0.86) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (23, 12, 1, 2, 1.25) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (24, 19, 2, 1, 1.94) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (25, 11, 4, 5, 0.8) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (26, 17, 11, 2, 1.65) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (27, 20, 7, 4, 0.17) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (28, 4, 19, 1, 1.38) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (29, 5, 13, 3, 0.41) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (30, 18, 3, 2, 0.75) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (31, 20, 18, 3, 1.38) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (32, 11, 7, 3, 0.23) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (33, 15, 7, 5, 0.81) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (34, 6, 13, 5, 1.35) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (35, 3, 11, 4, 1.85) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (36, 1, 7, 1, 0.9) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (37, 12, 5, 5, 1.63) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (38, 20, 20, 1, 0.96) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (39, 15, 19, 2, 0.24) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (40, 14, 6, 2, 1.85) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (41, 4, 19, 5, 0.15) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (42, 4, 5, 1, 1.26) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (43, 9, 17, 1, 0.14) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (44, 12, 20, 5, 0.53) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (45, 5, 17, 2, 1.64) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (46, 4, 19, 1, 0.15) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (47, 14, 1, 3, 1.81) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (48, 4, 9, 5, 0.66) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (49, 2, 4, 4, 1.41) ON CONFLICT DO NOTHING;
INSERT INTO order_items VALUES (50, 19, 19, 5, 1.49) ON CONFLICT DO NOTHING;
