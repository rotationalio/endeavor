import os
import json


def load_responses() -> dict:
    """
    Load response fixtures from a directory.
    """

    responses = {}
    fixtures_dir = os.path.join(os.path.dirname(__file__), "fixtures")
    for filename in os.listdir(fixtures_dir):
        if filename.endswith(".json"):
            with open(os.path.join(fixtures_dir, filename), "r") as f:
                data = json.load(f)
                method = data.get("method", None)
                if method is None:
                    raise ValueError(f"Expected field 'method' in {filename}")
                path = data.get("path", None)
                if path is None:
                    raise ValueError(f"Expected field 'path' in {filename}")

                key = (method.upper(), path)
                if key in responses:
                    raise ValueError(
                        f"Duplicate response for {key} while processing {filename}"
                    )
                responses[key] = data.get("response")
    return responses
