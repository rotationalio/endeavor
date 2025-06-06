import os
import requests
import threading
import socketserver

from mock.openai import OpenAIHandler
from mock.responses import load_responses


def start_openai(port=8002):
    """
    Start the mock OpenAI server.
    """

    httpd = socketserver.TCPServer(("localhost", port), OpenAIHandler)
    server_thread = threading.Thread(target=httpd.serve_forever, daemon=True)
    server_thread.start()
    return httpd


def test_openai():
    """
    Test the mock OpenAI server.
    """

    responses = load_responses()
    assert len(responses) > 0

    port = os.environ.get("MOCK_BIND_ADDR", 8002)
    server = start_openai(port)
    base_url = f"http://localhost:{port}"
    try:
        for (method, path), response in responses.items():
            if method == "POST":
                rep = requests.post(
                    base_url + path,
                    headers={"Content-Type": "application/json"},
                    json=response,
                )
                assert rep.status_code == 200
                assert rep.json() == response
            elif method == "GET":
                rep = requests.get(base_url + path)
                assert rep.status_code == 200
                assert rep.json() == response
    finally:
        server.shutdown()
        server.server_close()
