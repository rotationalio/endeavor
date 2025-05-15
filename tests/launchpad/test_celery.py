import os
import sys
import pytest
from unittest import mock


@pytest.fixture(autouse=True)
def clean_celery():
    """
    Clear the Celery app module cache before each test.
    """

    if "launchpad.celery" in sys.modules:
        del sys.modules["launchpad.celery"]
    yield


@pytest.mark.parametrize(
    "env_dict, broker_url, result_backend",
    [
        (
            {"LAUNCHPAD_BROKER_URL": "amqp://localhost:5672/0"},
            "amqp://localhost:5672/0",
            "redis://localhost:6379/0",
        ),
        (
            {"LAUNCHPAD_RESULT_BACKEND": "sqlite:///results.db"},
            "redis://localhost:6379/0",
            "sqlite:///results.db",
        ),
        (
            {
                "LAUNCHPAD_BROKER_URL": "amqp://localhost:5672/0",
                "LAUNCHPAD_RESULT_BACKEND": "sqlite:///results.db",
            },
            "amqp://localhost:5672/0",
            "sqlite:///results.db",
        ),
    ],
)
def test_celery_config(env_dict, broker_url, result_backend):
    """
    Test the Celery app configuration with different environment variables.
    """

    # Import the Celery app with a specific environment
    with mock.patch.dict(os.environ, env_dict, clear=True):
        # Import the Celery app after setting the environment variables
        from launchpad.celery import app

        assert app.conf.broker_url == broker_url
        assert app.conf.result_backend == result_backend
