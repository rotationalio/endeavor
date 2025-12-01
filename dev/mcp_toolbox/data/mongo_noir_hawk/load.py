import json
from pymongo import MongoClient
import sys

# The default connection string will connect to the MongoDB instance in the
# docker compose for development.
MONGO_CONNECTION = "mongodb://rotational:theeaglefliesatdawn@localhost:27017"

# Ensure this DB name is unique because the whole DB will get dropped when
# this file runs.
MONGO_DB_NAME = "noir_hawk"


def load_into_mongo(filename):
    try:
        # Connect to mongo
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
    except Exception as exc:
        print(exc)
    finally:
        mongo.close()
        print("Loaded noir_hawk database.")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python load.py <filename>.jsonl")
        sys.exit(1)
    filename = sys.argv[1]
    load_into_mongo(filename)
