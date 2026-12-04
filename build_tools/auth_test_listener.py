#!/usr/bin/env python3
"""
Local auth test listener for testing/troubleshoting 
our application when it fails. Prints debug
information about the connection that failed.
"""

import re
import sys
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, HTTPServer

_SCRUB = re.compile(r"(gh[pousr]_[A-Za-z0-9]+|x-access-token:[^@\s]*)")

_RESULTS_PATH = "test.log"


def _redact(text: str) -> str:
    return _SCRUB.sub("[REDACTED]", text)


def _record(line: str) -> None:
    with open(_RESULTS_PATH, "a") as f:
        f.write(line + "\n")


class TestHandler(BaseHTTPRequestHandler):
    def _note_and_respond(self) -> None:
        auth = self.headers.get("Authorization")
        has_creds = auth is not None
        cred_len = len(auth) if auth else 0

        ts = datetime.now(timezone.utc).isoformat()
        safe_path = _redact(self.path)
        _record(
            f"[{ts}] OBSERVED: {self.command} {safe_path!r} "
            f"arrived at this listener. "
            f"credentials_attached={has_creds} "
            f"(authorization header length={cred_len} bytes, value discarded)."
        )
        if has_creds:
            _record("  -> Credentials were present!")
            self.send_response(200)
            self.end_headers()
        else:
            self.send_error(401)  # sends the standard "Unauthorized" reason

    def do_GET(self) -> None:
        self._note_and_respond()

    def do_POST(self) -> None:
        self._note_and_respond()

    def log_message(self, *_args) -> None:
        return


def main() -> None:
    global _RESULTS_PATH
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 9999
    if len(sys.argv) > 2:
        _RESULTS_PATH = sys.argv[2]
    server = HTTPServer(("127.0.0.1", port), TestHandler)
    print(
        f"auth test listener on http://127.0.0.1:{port} "
        f"(tests presence of credentials, results -> {_RESULTS_PATH}) Ctrl-C to stop.",
        flush=True,
    )
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nstopped.", flush=True)


if __name__ == "__main__":
    main()
