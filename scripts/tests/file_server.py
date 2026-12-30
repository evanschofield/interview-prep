"""Serves one file on a free loopback port, to test downloads without the real model host.

Usage: file_server.py FILE STATE_DIR [--no-range]
Writes the port to STATE_DIR/port and one line per request, with its Range header, to STATE_DIR/requests.
"""

import http.server
import pathlib
import sys

content = pathlib.Path(sys.argv[1]).read_bytes()
state = pathlib.Path(sys.argv[2])
supports_range = "--no-range" not in sys.argv


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        requested = self.headers.get("Range", "")
        with (state / "requests").open("a") as log:
            log.write(f"{self.path} {requested or '-'}\n")
        start = 0
        if supports_range and requested.startswith("bytes="):
            start = int(requested[len("bytes=") :].split("-")[0])
            self.send_response(206)
            self.send_header("Content-Range", f"bytes {start}-{len(content) - 1}/{len(content)}")
        else:
            self.send_response(200)
        self.send_header("Content-Length", str(len(content) - start))
        self.end_headers()
        self.wfile.write(content[start:])

    def log_message(self, *_: object) -> None:
        pass


server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
(state / "port.tmp").write_text(str(server.server_port))
(state / "port.tmp").rename(state / "port")
server.serve_forever()
