import psycopg2
import sys
from psycopg2.extensions import ISOLATION_LEVEL_AUTOCOMMIT

DB_PARAMS = {
    "dbname": "floormart",
    "host": "localhost",
    "port": 6543,
    "user": "rotational",
    "password": "theeaglefliesatdawn",
}


def create_floormart_db():
    try:
        params = dict(DB_PARAMS)
        params["dbname"] = "postgres"

        conn = psycopg2.connect(**params)
        conn.set_isolation_level(ISOLATION_LEVEL_AUTOCOMMIT)

        cur = conn.cursor()

        cur.execute(f"DROP DATABASE IF EXISTS {DB_PARAMS['dbname']};")
        cur.execute(f"CREATE DATABASE {DB_PARAMS['dbname']};")
    except Exception as e:
        print(f"Error: {e}")
    finally:
        if "cur" in locals():
            cur.close()
        if "conn" in locals():
            conn.close()


def load_sql_file(file_path):
    try:
        with open(file_path, "r") as f:
            sql_content = f.read()

        conn = psycopg2.connect(**DB_PARAMS)
        cur = conn.cursor()

        cur.execute("BEGIN")

        commands = [
            stmt.strip() for stmt in sql_content.split(";") if stmt.strip()
        ]  # noqa:E501

        for command in commands:
            cur.execute(command)

        conn.commit()

        # summary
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

    except Exception as e:
        print(f"Error: {e}")
    finally:
        if "cur" in locals():
            cur.close()
        if "conn" in locals():
            conn.close()

    print("Loaded data for postgres floormart.")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python load.py <file_path>.sql")
        sys.exit(1)
    file_path = sys.argv[1]

    create_floormart_db()
    load_sql_file(file_path)
