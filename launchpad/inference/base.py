import os
from prompt_logger import PromptLogger


class BaseInferenceClient:
    def __init__(self):
        """
        Base class for inference clients.
        """

        logger_enabled = os.getenv("PROMPT_LOGGER_ENABLED", "false").lower() == "true"
        if logger_enabled:
            self.logger = PromptLogger(
                namespace=os.getenv("PROMPT_LOGGER_NAMESPACE", "launchpad"),
                database=os.getenv("PROMPT_LOGGER_DATABASE", "sqlite:///prompts.db"),
            )
        else:
            self.logger = None

    def completion(self, model: str, messages: list[str], **kwargs) -> str:
        """
        The completion method is a standardized interface for generating text
        completions using a model.

        Args:
            model (str): The model to use for inference.
            messages (list[str]): A list of messages to be used as input for the model.
            **kwargs: Additional keyword arguments for model-specific parameters.

        Returns:
            str: The generated completion.
        """

        raise NotImplementedError("This method should be overridden by subclasses.")
