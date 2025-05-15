import os
from celery import Celery

app = Celery(
    os.getenv("LAUNCHPAD_APP_NAME", "launchpad"),
    broker=os.getenv("LAUNCHPAD_BROKER_URL", "redis://localhost:6379/0"),
    backend=os.getenv("LAUNCHPAD_RESULT_BACKEND", "redis://localhost:6379/0"),
    include=["launchpad.tasks"],
)

if __name__ == "__main__":
    app.start()
