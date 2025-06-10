import os
from http.server import HTTPServer

from .openai import OpenAIHandler

if __name__ == "__main__":
    bindaddr = os.environ.get("MOCK_BIND_ADDR", ":8002")
    addr, port = bindaddr.split(":")
    port = int(port)
    server = HTTPServer(
        (addr, port),
        OpenAIHandler,
    )
    print(f"Mock OpenAI server running on {bindaddr}")
    server.serve_forever()
