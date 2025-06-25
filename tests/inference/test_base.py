import os
import pytest
from unittest.mock import patch

from launchpad.inference.base import BaseInferenceClient


class TestBaseInferenceClient:
    """
    Tests for the BaseInferenceClient class.
    """

    def test_prompt_logger(self):
        """
        Test that the prompt logger is initialized correctly.
        """

        mock_env = {
            "PROMPT_LOGGER_ENABLED": "true",
            "PROMPT_LOGGER_NAMESPACE": "test_namespace",
            "PROMPT_LOGGER_DATABASE": "sqlite:///test_prompts.db",
        }

        with patch.dict(os.environ, mock_env, clear=True):
            client = BaseInferenceClient()
            assert client.logger is not None
            assert client.logger.namespace == "test_namespace"
            assert client.logger.database == "sqlite:///test_prompts.db"

    @pytest.mark.parametrize("env", [{"PROMPT_LOGGER_ENABLED": "false"}, {}])
    def test_no_prompt_logger(self, env):
        """
        Test that the prompt logger is not initialized when disabled.
        """

        with patch.dict(os.environ, env, clear=True):
            client = BaseInferenceClient()
            assert client.logger is None
