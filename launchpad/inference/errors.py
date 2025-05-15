class RetryableError(Exception):
    """
    Exception raised for errors that can be retried, preferably with exponential
    backoff.
    """

    pass


class UnprocessableError(Exception):
    """
    Exception raised for errors that are not retryable and require user intervention.
    """

    pass


class ConnectionError(UnprocessableError):
    """
    Exception raised for connection errors which require request or configuration
    changes.
    """

    pass


class TimeoutError(RetryableError):
    """
    Exception raised for timeout errors which can be retried.
    """

    pass


class AuthenticationError(UnprocessableError):
    """
    Exception raised for authentication errors which require configuration changes.
    """

    pass


class BadRequestError(UnprocessableError):
    """
    Exception raised for bad request errors which require changes to the API request.
    """

    pass


class InternalServerError(RetryableError):
    """
    Exception raised for internal server errors which is not our fault.
    """

    pass


class RateLimitError(RetryableError):
    """
    Exception raised for rate limit errors which can occur when using APIs too
    frequently.
    """

    pass
