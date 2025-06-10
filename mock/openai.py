import json
from http.server import BaseHTTPRequestHandler

from .responses import load_responses


class OpenAIHandler(BaseHTTPRequestHandler):
    """
    Handler that implements the OpenAI API spec.
    """

    def __init__(self, *args, **kwargs):
        self.responses = load_responses()
        super().__init__(*args, **kwargs)

    def do_POST(self):
        """
        Handle POST requests to generate text completions.
        """

        # Read the request body
        content_length = int(self.headers["Content-Length"])
        post_data = self.rfile.read(content_length)

        # Process the request and generate a response
        self.handle_post_request(self.path, post_data)

    def handle_post_request(self, path: str, data: bytes):
        """
        Process the incoming request data and return a response.

        Args:
            data (bytes): The request data.

        Returns:
            str: The generated response.
        """

        # Lookup the response from the url path
        response = self.responses.get(("POST", path), None)
        if response is None:
            self.send_error(404, "Not Found")
            return

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(response).encode("utf-8"))
