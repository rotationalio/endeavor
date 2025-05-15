import time
import random


def exp_backoff(
    func,
    max_retries=5,
    base_delay=1,
    max_delay=60,
    jitter=True,
    on_exception=Exception,
    *args,
    **kwargs,
):
    """
    Retry a function with exponential backoff.

    Args:
        func (callable): The function to retry.
        max_retries (int): Maximum number of retries.
        base_delay (int): Base delay in seconds for the first retry.
        max_delay (int): Maximum delay in seconds between retries.
        jitter (bool): Whether to add jitter to the delay.
        on_exception (Exception): The exception to catch for retries.
        *args: Positional arguments to pass to the function.
        **kwargs: Keyword arguments to pass to the function.

    Returns:
        Any: The result of the function if successful.

    Raises:
        Exception: If the function fails after max_retries.
    """

    def wrapper(*args, **kwargs):
        return func(*args, **kwargs)

    if max_retries <= 0:
        return wrapper(*args, **kwargs)

    for attempt in range(max_retries):
        try:
            return wrapper(*args, **kwargs)
        except on_exception:
            if attempt == max_retries - 1:
                raise
            delay = min(base_delay * (2**attempt), max_delay)
            if jitter:
                delay += random.uniform(0, base_delay)
            time.sleep(delay)
    return wrapper
