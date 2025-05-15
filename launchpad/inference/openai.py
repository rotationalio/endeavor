import openai

from . import errors
from .base import BaseInferenceClient


class OpenAIClient(BaseInferenceClient):
    """
    OpenAI inference client for generating text completions using OpenAI's API.
    """

    def __init__(self, **kwargs):
        """
        Initialize the OpenAI inference client.
        """

        super().__init__()
        self.client = openai.OpenAI(**kwargs)
        if self.logger is not None:
            self.logger.attach_to_client(self.client)

    def completion(self, model: str, messages: list[str], **kwargs) -> str:
        """
        Generate a text completion using OpenAI's API and handle errors.

        Args:
            model (str): The model to use for inference.
            messages (list[str]): A list of messages to be used as input for the model.
            **kwargs: Additional keyword arguments for model-specific parameters.

        Returns:
            str: The generated completion.
        """

        try:
            response = self.client.chat.completions.create(
                model=model, messages=messages, **kwargs
            )
        except openai.APIConnectionError as e:
            raise errors.ConnectionError(
                "Connection error occurred during inference"
            ) from e
        except openai.AuthenticationError as e:
            raise errors.AuthenticationError(
                "Authentication error occurred during inference"
            ) from e
        except openai.BadRequestError as e:
            raise errors.BadRequestError(
                "Bad request error occurred during inference"
            ) from e
        except openai.InternalServerError as e:
            raise errors.InternalServerError(
                "Internal server error occurred during inference"
            ) from e
        except openai.RateLimitError as e:
            raise errors.RateLimitError(
                "Rate limit error occurred during inference"
            ) from e
        except openai.APIError as e:
            raise errors.UnprocessableError(
                "API error occurred during inference"
            ) from e

        return response.choices[0].message.content
