import json
import os
import sys

from pymongo import MongoClient

# Default matches local docker-compose port mapping; override for in-network seeding.
MONGO_CONNECTION = os.environ.get(
    "MONGO_CONNECTION",
    "mongodb://rotational:theeaglefliesatdawn@localhost:27017",
)

# Ensure this DB name is unique because the whole DB will get dropped when
# this file runs.
MONGO_DB_NAME = "noir_hawk"


def seed_force() -> bool:
    return os.environ.get("MCP_SEED_FORCE", "").lower() in ("1", "true", "yes")


def noir_hawk_already_seeded() -> bool:
    """True if noir_hawk exists and has at least one document."""
    mongo = MongoClient(MONGO_CONNECTION)
    try:
        if MONGO_DB_NAME not in mongo.list_database_names():
            return False
        db = mongo[MONGO_DB_NAME]
        for name in db.list_collection_names():
            if db[name].count_documents({}) > 0:
                return True
        return False
    finally:
        mongo.close()


def load_into_mongo(filename):
    mongo = None
    try:
        mongo = MongoClient(MONGO_CONNECTION)

        # Drop the db first to clear it out
        mongo.drop_database(MONGO_DB_NAME)
        db = mongo.get_database(MONGO_DB_NAME)

        # Open the JSONL file and load each line as a JSON document into mongo
        with open(filename, "r", encoding="utf-8") as jsonl_file:
            for line in jsonl_file:
                line = line.strip()
                if line:
                    doc = json.loads(line)
                    # The collection name is the document type string
                    collname = doc.get("document_type", "default")
                    coll = db.get_collection(collname)
                    coll.insert_one(doc)

        # Summary
        with db.list_collections() as cursor:
            for collection in cursor:
                print(
                    f"* Loaded {db.get_collection(collection['name']).count_documents({})} documents into {collection['name']}"  # noqa:E501
                )
        print("Loaded noir_hawk database.")
    except Exception as exc:
        print(exc)
        raise
    finally:
        if mongo is not None:
            mongo.close()


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python load.py <filename>.jsonl")
        sys.exit(1)
    filename = sys.argv[1]

    if not seed_force() and noir_hawk_already_seeded():
        print(
            "MongoDB noir_hawk already has data; skipping "
            "(set MCP_SEED_FORCE=1 to reload)."
        )
        sys.exit(0)

    load_into_mongo(filename)
