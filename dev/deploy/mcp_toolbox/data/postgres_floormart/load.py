import os
import sys

import psycopg2
from psycopg2.extensions import ISOLATION_LEVEL_AUTOCOMMIT

DB_PARAMS = {
    "dbname": os.environ.get("PGDATABASE", "floormart"),
    "host": os.environ.get("PGHOST", "localhost"),
    "port": int(os.environ.get("PGPORT", "6543")),
    "user": os.environ.get("PGUSER", "rotational"),
    "password": os.environ.get("PGPASSWORD", "theeaglefliesatdawn"),
}


def seed_force() -> bool:
    return os.environ.get("MCP_SEED_FORCE", "").lower() in ("1", "true", "yes")


def floormart_already_seeded() -> bool:
    """True if floormart exists and the products table has rows."""
    admin = dict(DB_PARAMS)
    admin["dbname"] = "postgres"
    conn = cur = None
    try:
        conn = psycopg2.connect(**admin)
        cur = conn.cursor()
        cur.execute(
            "SELECT 1 FROM pg_database WHERE datname = %s",
            (DB_PARAMS["dbname"],),
        )
        if cur.fetchone() is None:
            return False
    except psycopg2.Error:
        return False
    finally:
        if cur is not None:
            cur.close()
        if conn is not None:
            conn.close()

    conn = cur = None
    try:
        conn = psycopg2.connect(**DB_PARAMS)
        cur = conn.cursor()
        cur.execute(
            """
            SELECT EXISTS (
              SELECT 1 FROM information_schema.tables
              WHERE table_schema = 'public' AND table_name = 'products'
            )
            """
        )
        if not cur.fetchone()[0]:
            return False
        cur.execute("SELECT COUNT(*) FROM products")
        return cur.fetchone()[0] > 0
    except psycopg2.Error:
        return False
    finally:
        if cur is not None:
            cur.close()
        if conn is not None:
            conn.close()


def create_floormart_db():
    params = dict(DB_PARAMS)
    params["dbname"] = "postgres"

    conn = psycopg2.connect(**params)
    conn.set_isolation_level(ISOLATION_LEVEL_AUTOCOMMIT)
    cur = conn.cursor()
    try:
        cur.execute(f"DROP DATABASE IF EXISTS {DB_PARAMS['dbname']};")
        cur.execute(f"CREATE DATABASE {DB_PARAMS['dbname']};")
    finally:
        cur.close()
        conn.close()


def load_sql_file(file_path):
    with open(file_path, "r") as f:
        sql_content = f.read()

    conn = psycopg2.connect(**DB_PARAMS)
    cur = conn.cursor()
    try:
        cur.execute("BEGIN")

        commands = [
            stmt.strip() for stmt in sql_content.split(";") if stmt.strip()
        ]  # noqa:E501

        for command in commands:
            cur.execute(command)

        conn.commit()

        for tablename in [
            "products",
            "suppliers",
            "customers",
            "orders",
            "order_items",
        ]:
            cur.execute(f"SELECT COUNT(*) FROM {tablename};")
            record_count = cur.fetchone()[0]
            print(f"* Inserted {record_count} records into {tablename}")
    finally:
        cur.close()
        conn.close()

    print("Loaded data for postgres floormart.")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python load.py <file_path>.sql")
        sys.exit(1)
    file_path = sys.argv[1]

    if not seed_force() and floormart_already_seeded():
        print(
            "Postgres floormart already has data; skipping "
            "(set MCP_SEED_FORCE=1 to reload)."
        )
        sys.exit(0)

    create_floormart_db()
    load_sql_file(file_path)
