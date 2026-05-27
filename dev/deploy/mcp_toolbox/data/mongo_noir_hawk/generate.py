import json
from faker import Faker
import sys
import random
import datetime

faker = Faker()


def generate_network_log():
    return {
        "_id": faker.uuid4(),
        "document_type": "network_log",
        "timestamp": faker.unix_time(
            start_datetime=datetime.datetime.fromisoformat(
                "2021-01-21T12:34:56.123456Z"
            ),
        ),
        "source_ip": faker.ipv4_public(),
        "destination_ip": faker.ipv4_public(),
        "protocol": random.choice(["TCP", "UDP"]),
        "port": faker.port_number(is_system=True),
        "event_type": random.choice(
            ["data_transfer", "login_attempt", "malware", "ddos"]
        ),
    }


def generate_security_event():
    return {
        "_id": faker.uuid4(),
        "document_type": "security_event",
        "timestamp": faker.unix_time(
            start_datetime=datetime.datetime.fromisoformat(
                "2021-01-21T12:34:56.123456Z"
            ),
        ),
        "event_type": random.choice(
            ["firewall_alert", "user_login", "system_error"],
        ),
        "description": faker.text(ext_word_list=nautical_words),
        "user": faker.user_name(),
        "severity": random.choice(["low", "medium", "high"]),
    }


def generate_threat_intelligence_report():
    return {
        "_id": faker.uuid4(),
        "document_type": "threat_intelligence_report",
        "timestamp": faker.unix_time(
            start_datetime=datetime.datetime.fromisoformat(
                "2021-01-21T12:34:56.123456Z"
            ),
        ),
        "report_id": faker.uuid4(),
        "threat_type": random.choice(
            ["malware", "ddos", "phishing", "zero-day"],
        ),
        "description": faker.text(ext_word_list=nautical_words),
        "source": random.choice(["firewall", "siem", "threatdb"]),
    }


def generate_incident_response():
    return {
        "_id": faker.uuid4(),
        "document_type": "incident_response",
        "timestamp": faker.unix_time(
            start_datetime=datetime.datetime.fromisoformat(
                "2021-01-21T12:34:56.123456Z"
            ),
        ),
        "summary": faker.text(ext_word_list=nautical_words),
        "teams_involved": random.choices(
            ["security_team", "it", "forensics", "human_resources", "ops"],
            k=random.randint(2, 4),
        ),
        "status": random.choice(["open", "closed", "on_hold"]),
    }


def generate_user_activity_log():
    return {
        "_id": faker.uuid4(),
        "document_type": "user_activity_log",
        "timestamp": faker.unix_time(
            start_datetime=datetime.datetime.fromisoformat(
                "2021-01-21T12:34:56.123456Z"
            ),
        ),
        "user": faker.user_name(),
        "action": random.choice(
            ["login", "file_access", "password_reset", "config_change"],
        ),
        "device_type": random.choice(
            ["windows", "darwin", "linux", "android", "ios", "bsd"]
        ),
        "location": dict(
            zip(
                ["lat", "lon", "city", "country", "zone"],
                faker.location_on_land(),
            )
        ),
    }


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


def generate_documents(filename):
    document_functions = [
        generate_network_log,
        generate_security_event,
        generate_threat_intelligence_report,
        generate_incident_response,
        generate_user_activity_log,
    ]

    with open(filename, "w", encoding="utf-8") as f:
        for docf in document_functions:
            for _ in range(20):
                try:
                    doc = docf()
                    json.dump(doc, f, separators=(",", ":"))
                    f.write("\n")
                except Exception as exc:
                    print(exc)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python generate.py <filename>.jsonl")
        sys.exit(1)
    filename = sys.argv[1]
    generate_documents(filename)
