import pytest
from unittest.mock import patch, Mock

from launchpad import tasks
from launchpad.inference.errors import RetryableError


@pytest.fixture(autouse=True)
def reset_client():
    """
    Create a new mock OpenAIClient for each test.
    """

    tasks.client = None


@patch("launchpad.tasks.OpenAIClient", autospec=True)
def test_generate_text(mock_class):
    """
    Test the generate_text function with a mock OpenAIClient.
    """

    mock_client = Mock()
    mock_class.return_value = mock_client
    mock_client.completion.return_value = "I am a language model."

    result = tasks.generate_text(
        provider="openai",
        model="gpt-3.5-turbo",
        messages=["Hello, how are you?"],
    )
    assert result == "I am a language model."

    mock_client.completion.assert_called_once_with(
        model="gpt-3.5-turbo",
        messages=["Hello, how are you?"],
    )

    # Should use the cached client for subsequent calls
    result = tasks.generate_text(
        provider="openai",
        model="gpt-3.5-turbo",
        messages=["Hello, how are you?"],
    )
    assert result == "I am a language model."


@patch("launchpad.tasks.OpenAIClient", autospec=True)
def test_generate_text_invalid_provider(mock_class):
    """
    Test the generate_text function with an invalid provider.
    """

    mock_client = Mock()
    mock_class.return_value = mock_client

    with pytest.raises(ValueError, match="Unsupported provider: invalid_provider"):
        tasks.generate_text(
            provider="invalid_provider",
            model="gpt-3.5-turbo",
            messages=["Hello, how are you?"],
        )
    mock_client.completion.assert_not_called()


@patch("launchpad.tasks.OpenAIClient", autospec=True)
def test_generate_retry(mock_class):
    """
    The generate_text function should retry on a RetryableError.
    """

    mock_client = Mock()
    mock_class.return_value = mock_client
    mock_client.completion.side_effect = [
        RetryableError("Retryable error"),
        "I am a language model.",
    ]

    result = tasks.generate_text(
        provider="openai",
        model="gpt-3.5-turbo",
        messages=["Hello, how are you?"],
    )
    assert result == "I am a language model."
    assert mock_client.completion.call_count == 2


@patch("launchpad.tasks.OpenAIClient", autospec=True)
def test_generate_max_retries(mock_class):
    """
    The generate_text function should eventually fail after max retries.
    """

    mock_client = Mock()
    mock_class.return_value = mock_client
    mock_class.side_effect = [RetryableError() for _ in range(5)]

    with pytest.raises(RetryableError):
        tasks.generate_text(
            provider="openai",
            model="gpt-3.5-turbo",
            messages=["Hello, how are you?"],
        )
