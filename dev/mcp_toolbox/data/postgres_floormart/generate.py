from faker import Faker
import sys

faker = Faker()


def generate_product_rows(count):
    return [
        {
            "id": i + 1,
            "name": faker.word(ext_word_list=nautical_words),
            "description": faker.sentence(ext_word_list=nautical_words),
            "price": round(faker.random_int(10, 200) / 100, 2),
            "category": faker.word(ext_word_list=nautical_words),
        }
        for i in range(count)
    ]


def generate_supplier_rows(count):
    return [
        {
            "id": i + 1,
            "name": faker.company(),
            "contact_info": f"Phone: {faker.phone_number()} Email: {faker.safe_email()}",  # noqa:E501
            "address": faker.address(),
        }
        for i in range(count)
    ]


def generate_customer_rows(count):
    return [
        {
            "id": i + 1,
            "name": faker.first_name() + " " + faker.last_name(),
            "email": faker.safe_email(),
            "phone": faker.phone_number(),
        }
        for i in range(count)
    ]


def generate_order_rows(count, customers):
    return [
        {
            "id": i + 1,
            "customer_id": faker.random_int(1, len(customers)),
            "order_date": faker.date_this_decade(),
            "total_amount": round(faker.random_int(10, 500) / 100, 2),
        }
        for i in range(count)
    ]


def generate_order_item_rows(count, orders, products):
    return [
        {
            "id": i + 1,
            "order_id": faker.random_int(1, len(orders)),
            "product_id": faker.random_int(1, len(products)),
            "quantity": faker.random_int(1, 5),
            "price": round(faker.random_int(10, 200) / 100, 2),
        }
        for i in range(count)
    ]


def main(filename):
    # Generate data for each table
    products = generate_product_rows(20)
    suppliers = generate_supplier_rows(10)
    customers = generate_customer_rows(15)
    orders = generate_order_rows(20, customers)
    order_items = generate_order_item_rows(50, orders, products)

    # Create statements
    create_sql = """CREATE TABLE IF NOT EXISTS products (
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
"""

    # Generate insert statements
    insert_sql = ""
    for row in products:
        insert_sql += f"INSERT INTO products VALUES ({row['id']}, '{row['name']}', '{row['description']}', {row['price']}, '{row['category']}') ON CONFLICT DO NOTHING;\n"  # noqa:E501

    for row in suppliers:
        insert_sql += f"INSERT INTO suppliers VALUES ({row['id']}, '{row['name']}', '{row['contact_info']}', '{row['address']}') ON CONFLICT DO NOTHING;\n"  # noqa:E501

    for row in customers:
        insert_sql += f"INSERT INTO customers VALUES ({row['id']}, '{row['name']}', '{row['email']}', '{row['phone']}') ON CONFLICT DO NOTHING;\n"  # noqa:E501

    for row in orders:
        insert_sql += f"INSERT INTO orders VALUES ({row['id']}, {row['customer_id']}, '{row['order_date']}', {row['total_amount']}) ON CONFLICT DO NOTHING;\n"  # noqa:E501

    for row in order_items:
        insert_sql += f"INSERT INTO order_items VALUES ({row['id']}, {row['order_id']}, {row['product_id']}, {row['quantity']}, {row['price']}) ON CONFLICT DO NOTHING;\n"  # noqa:E501

    # Write all to file
    with open(filename, "w") as f:
        f.write(create_sql)
        f.write("\n")
        f.write(insert_sql)


nautical_words = [
    "anchor",
    "belay",
    "belaying",
    "bell",
    "billet",
    "binnacle",
    "boom",
    "boomvang",
    "bowsprit",
    "bulwark",
    "buoy",
    "cable",
    "carrack",
    "chart",
    "clew",
    "compass",
    "davit",
    "deck",
    "derrick",
    "fluke",
    "forecastle",
    "frigate",
    "gaff",
    "gunwales",
    "halyard",
    "hatch",
    "haul",
    "hawsepipe",
    "heave",
    "heaving",
    "helm",
    "hold",
    "hounds",
    "hove",
    "hull",
    "jib",
    "jibbing",
    "kedge",
    "keel",
    "kelp",
    "loosting",
    "luff",
    "luffing",
    "mainbrace",
    "mainsail",
    "mainsheet",
    "mast",
    "mizzen",
    "north",
    "port",
    "reaching",
    "ribs",
    "rigging",
    "rudder",
    "sail",
    "sails",
    "schooner",
    "sheet",
    "sloop",
    "south",
    "spar",
    "spars",
    "spray",
    "spritsail",
    "stanchion",
    "starboard",
    "staysail",
    "stern",
    "sternpost",
    "swab",
    "tack",
    "tacking",
    "tackline",
    "taffrail",
    "tiller",
    "tug",
    "tugboat",
    "wheel",
    "yardarm",
]


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python script.py <filename>.sql")
        sys.exit(1)
    main(sys.argv[1])
