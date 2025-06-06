from .celery import app
from .inference import errors
from .backoff import exp_backoff
from .inference.openai import OpenAIClient

# Singleton to avoid multiple initializations of the OpenAI client
client = None


def get_or_create_client(provider: str, base_url: str = None):
    """
    Get or create an inference client based on the provider.

    Args:
        provider (str): The inference provider to use (e.g., "openai").

    Returns:
        BaseInferenceClient: An instance of the appropriate inference client.
    """

    if provider.casefold() == "openai":
        global client
        if client is None:
            client = OpenAIClient(
                base_url=base_url,
            )
        return client
    else:
        raise ValueError(f"Unsupported provider: {provider}")


@app.task
def generate_text(
    provider: str = "",
    provider_url: str = "",
    model: str = "",
    model_parameters: dict = None,
    messages: list[str] = None,
) -> str:
    """
    Celery task to generate text using an inference provider.

    Args:
        provider (str): The inference provider to use (e.g., "openai").
        model (str): The model to use for inference.
        messages (list[str]): A list of messages to be used as input for the model.
        **kwargs: Additional keyword arguments for model-specific parameters.

    Returns:
        str: The generated text completion.
    """

    client = get_or_create_client(provider, base_url=provider_url)
    params = model_parameters if model_parameters else {}
    return exp_backoff(
        client.completion,
        on_exception=errors.RetryableError,
        model=model,
        messages=messages,
        **params,
    )
