#!/usr/bin/env python3
"""Print a Guidelight access token as an Authorization header value.

Usage:
    python3 dev/scripts/print_bearer_token.py
    python3 dev/scripts/print_bearer_token.py --setup-venv
    python3 dev/scripts/print_bearer_token.py --help

The script reads ENDEAVOR_URL, ENDEAVOR_CLIENT_ID, ENDEAVOR_CLIENT_SECRET,
and optionally ENDEAVOR_AUTH_URL from the environment. It prints the access
token as ``Bearer <auth_token>`` for temporary use with the Endeavor MCP
server. The token is not saved. Treat terminal output as a secret.

Use --setup-venv to create dev/scripts/.venv, install the latest guidelight
package from PyPI, and run this script in that environment.
"""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
VENV_DIR = SCRIPT_DIR / ".venv"


def venv_python() -> Path:
    """Return the Python executable inside the script's virtual environment."""
    if os.name == "nt":
        return VENV_DIR / "Scripts" / "python.exe"
    return VENV_DIR / "bin" / "python"


def setup_venv() -> None:
    """Create the local virtual environment and install Guidelight from PyPI."""
    if not VENV_DIR.exists():
        subprocess.run([sys.executable, "-m", "venv", str(VENV_DIR)], check=True)

    subprocess.run(
        [str(venv_python()), "-m", "pip", "install", "--upgrade", "guidelight"],
        check=True,
    )


def run_in_venv() -> None:
    """Replace this process with the script's venv Python when it is available."""
    python = venv_python()
    if python.is_file() and sys.prefix != sys.base_prefix:
        return
    if python.is_file():
        os.execv(str(python), [str(python), str(Path(__file__).resolve())])


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--setup-venv",
        action="store_true",
        help="install the latest guidelight package into dev/scripts/.venv",
    )
    args = parser.parse_args()

    try:
        if args.setup_venv:
            setup_venv()

        run_in_venv()

        from guidelight.client import Client

        client = Client()
        try:
            credentials = client._authenticate()
            print(f"Bearer {credentials.access_token}")
        finally:
            client.session.close()
    except (ImportError, OSError, subprocess.CalledProcessError, ValueError) as err:
        print(f"Could not get a Guidelight access token: {err}", file=sys.stderr)
        return 1
    except Exception as err:
        # SDK/network errors can vary; report the message without exposing secrets.
        print(f"Authentication failed: {err}", file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
