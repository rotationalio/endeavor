import os
import openai
import pytest
from unittest.mock import Mock, patch

from launchpad.inference import errors
from launchpad.inference.openai import OpenAIClient


@pytest.fixture
def mock_client(tmp_path):
    """
    Fixture to create a mock OpenAIClient.
    """

    # Mock env to get past the setup code
    mock_env = {
        "OPENAI_API_KEY": "test_key",
        "PROMPT_LOGGER_DATABASE": "sqlite:///" + str(tmp_path / "test.db"),
    }

    with patch.dict(
        os.environ,
        mock_env,
        clear=True,
    ):
        client = OpenAIClient()
        client.client = Mock()
        yield client


class TestOpenAIClient:
    """
    Test the OpenAIClient class.
    """

    def test_completion(self, mock_client):
        """
        Test using the OpenAIClient for text completion.
        """

        mock_response = Mock(
            choices=[
                Mock(
                    message=Mock(
                        content="I am a language model.",
                        role="assistant",
                    ),
                    finish_reason="stop",
                )
            ]
        )
        mock_client.client.chat = Mock()
        mock_client.client.chat.completions = Mock()
        mock_client.client.chat.completions.create = Mock(return_value=mock_response)

        assert (
            mock_client.completion(
                model="gpt-3.5-turbo",
                messages=["Hello, how are you?"],
            )
            == "I am a language model."
        )

    @pytest.mark.parametrize(
        "openai_error, expected_exception",
        [
            (openai.APIConnectionError(request=Mock()), errors.ConnectionError),
            (openai.APITimeoutError(Mock()), errors.ConnectionError),
            (
                openai.AuthenticationError(Mock(), response=Mock(), body=Mock()),
                errors.AuthenticationError,
            ),
            (
                openai.BadRequestError(Mock(), response=Mock(), body=Mock()),
                errors.BadRequestError,
            ),
            (
                openai.InternalServerError(Mock(), response=Mock(), body=Mock()),
                errors.InternalServerError,
            ),
            (
                openai.RateLimitError(Mock(), response=Mock(), body=Mock()),
                errors.RateLimitError,
            ),
            (
                openai.APIError(Mock(), request=Mock(), body=Mock()),
                errors.UnprocessableError,
            ),
        ],
    )
    def test_completion_errors(self, mock_client, openai_error, expected_exception):
        """
        Test handling of various errors during text completion.
        """

        mock_client.client.chat = Mock()
        mock_client.client.chat.completions = Mock()
        mock_client.client.chat.completions.create = Mock(side_effect=openai_error)

        with pytest.raises(expected_exception):
            mock_client.completion(
                model="gpt-3.5-turbo",
                messages=["Hello, how are you?"],
            )
