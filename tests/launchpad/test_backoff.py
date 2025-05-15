import pytest
from unittest.mock import patch

from launchpad import backoff


@pytest.mark.parametrize(
    "max_retries, expected_calls, delays",
    [
        (0, 1, []),
        (1, 1, []),
        (2, 2, [1]),
        (3, 3, [1, 2]),
        (4, 4, [1, 2, 4]),
        (5, 5, [1, 2, 4, 8]),
        (6, 6, [1, 2, 4, 8, 16]),
        (7, 7, [1, 2, 4, 8, 16, 32]),
        (8, 8, [1, 2, 4, 8, 16, 32, 60]),
    ],
)
def test_exp_backoff_retry(max_retries, expected_calls, delays):
    """
    Test that the exp_backoff function retries the expected number of times.
    """

    func_calls = 0

    def mock_function():
        nonlocal func_calls
        func_calls += 1
        raise Exception("Test exception")

    with patch("time.sleep") as mock_sleep:
        with pytest.raises(Exception):
            backoff.exp_backoff(
                mock_function,
                max_retries=max_retries,
                base_delay=1,
                max_delay=60,
                jitter=False,
                on_exception=Exception,
            )

    assert func_calls == expected_calls
    assert [call[0][0] for call in mock_sleep.call_args_list] == delays


@pytest.mark.parametrize(
    "max_retries, expected_calls, delays",
    [
        (0, 1, []),
        (1, 1, []),
        (2, 2, [1]),
        (3, 3, [1, 2]),
        (4, 4, [1, 2, 4]),
        (5, 5, [1, 2, 4, 8]),
    ],
)
def test_exp_backoff_jitter(max_retries, expected_calls, delays):
    """
    Test that the exp_backoff function adds jitter to the delay.
    """

    func_calls = 0

    def mock_function():
        nonlocal func_calls
        func_calls += 1
        raise Exception("Test exception")

    with patch("time.sleep") as mock_sleep:
        with pytest.raises(Exception):
            backoff.exp_backoff(
                mock_function,
                max_retries=max_retries,
                base_delay=1,
                max_delay=1000,
                jitter=True,
                on_exception=Exception,
            )

    assert func_calls == expected_calls
    assert [call[0][0] for call in mock_sleep.call_args_list] == pytest.approx(
        delays, abs=1
    )


def test_exp_backoff_no_retry():
    """
    Test that the exp_backoff function does not retry if the function succeeds.
    """

    func_calls = 0

    def mock_function():
        nonlocal func_calls
        func_calls += 1
        return "Success"

    with patch("time.sleep") as mock_sleep:
        result = backoff.exp_backoff(
            mock_function,
            max_retries=5,
            base_delay=1,
            max_delay=60,
            jitter=False,
            on_exception=Exception,
        )

    assert result == "Success"
    assert func_calls == 1
    assert not mock_sleep.called


def test_exp_backoff_different_exception():
    """
    Test that the exp_backoff function does not retry if a different exception is
    raised.
    """

    func_calls = 0

    def mock_function():
        nonlocal func_calls
        func_calls += 1
        raise ValueError("Different exception")

    with patch("time.sleep") as mock_sleep:
        with pytest.raises(ValueError):
            backoff.exp_backoff(
                mock_function,
                max_retries=5,
                base_delay=1,
                max_delay=60,
                jitter=False,
                on_exception=ArithmeticError,
            )
    assert func_calls == 1
    assert not mock_sleep.called
