# 00-std/python: HTTP requests & responses using ONLY the Python standard library
# (http.server + json). This is the Python parallel of ../go/main.go.
#
# Mental model if you come from other backends:
#   - ThreadingHTTPServer        ~ the server loop (Go's http.ListenAndServe)
#   - BaseHTTPRequestHandler     ~ ONE object that is both `req` and `res`;
#                                  you subclass it and add do_GET / do_POST methods
#   - self.path / self.command   ~ the URL+query and the HTTP method
#   - self.rfile / self.wfile    ~ raw request-body stream / raw response stream
#
# Key idea (same lesson as 00-std.go): the stdlib gives you NO magic. No router,
# no auto JSON, no param binding, no validation. You dispatch on the method and
# path by hand, read Content-Length to get the body, and json.dumps everything
# yourself. That's the point: see what FastAPI hides from you (compare ../../01-framework/python).
#
# Run:  python 00-std/python/main.py     then hit http://localhost:8080
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse, parse_qs

# ---------------------------------------------------------------------------
# "Domain types" + fake in-memory store
# ---------------------------------------------------------------------------
# Python has no struct tags; a VM is just a dict. The keys ARE the JSON field
# names (no marshalling layer between you and the wire). Go needed `json:"id"`
# tags precisely because Go field names are capitalized but JSON wants lowercase.
vms: dict[str, dict] = {
    "vm-1": {"id": "vm-1", "name": "web", "vcpus": 2},
    "vm-2": {"id": "vm-2", "name": "db", "vcpus": 4},
}


class Handler(BaseHTTPRequestHandler):
    # -----------------------------------------------------------------------
    # Helpers: in the stdlib you write these yourself (FastAPI returns dicts
    # and serializes for you; gin had c.JSON; here it's _json).
    # -----------------------------------------------------------------------
    def _json(self, status: int, body) -> None:
        # Same ORDER-MATTERS rule as Go: status line, then headers, then body.
        # Once you call end_headers() you can no longer change status/headers.
        payload = json.dumps(body).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def _error(self, status: int, msg: str) -> None:
        self._json(status, {"error": msg})

    # -----------------------------------------------------------------------
    # Routing. BaseHTTPRequestHandler dispatches by METHOD for you (it calls
    # do_GET / do_POST based on self.command), but routing by PATH is still
    # manual — exactly the switch/strings.TrimPrefix work you did in 00-std.go.
    # -----------------------------------------------------------------------
    def do_GET(self) -> None:
        parsed = urlparse(self.path)  # splits "/vms?limit=1" into path + query
        path = parsed.path
        if path == "/ping":
            self._json(200, {"message": "pong"})
        elif path == "/vms":
            self.list_vms(parse_qs(parsed.query))
        elif path.startswith("/vms/"):
            self.get_vm(path[len("/vms/"):])  # strip prefix to get the id
        else:
            self._error(404, "not found")

    def do_POST(self) -> None:
        if urlparse(self.path).path == "/vms":
            self.create_vm()
        else:
            self._error(404, "not found")

    # -----------------------------------------------------------------------
    # GET /vms?limit=N  -> reading QUERY parameters.
    # parse_qs gives {"limit": ["3"]} — values are LISTS and always strings,
    # always optional. Parse + default yourself (FastAPI does this from the
    # function signature; here it's all manual).
    # -----------------------------------------------------------------------
    def list_vms(self, query: dict[str, list[str]]) -> None:
        limit = len(vms)
        if "limit" in query:
            raw = query["limit"][0]
            try:
                n = int(raw)
            except ValueError:
                return self._error(400, "limit must be a non-negative integer")
            if n < 0:
                return self._error(400, "limit must be a non-negative integer")
            limit = n
        self._json(200, list(vms.values())[:limit])

    # -----------------------------------------------------------------------
    # POST /vms  -> reading and validating a JSON BODY.
    # There's no Content-Length magic: you must read exactly that many bytes
    # off the raw stream, then json.loads. Validation is 100% manual.
    # -----------------------------------------------------------------------
    def create_vm(self) -> None:
        length = int(self.headers.get("Content-Length", 0))
        raw = self.rfile.read(length)
        try:
            data = json.loads(raw)
        except json.JSONDecodeError as exc:
            return self._error(400, f"invalid JSON body: {exc}")

        # Manual validation (FastAPI/pydantic does all of this from the model).
        name = data.get("name")
        vcpus = data.get("vcpus")
        if not isinstance(name, str) or name.strip() == "":
            return self._error(422, "name is required")
        if not isinstance(vcpus, int) or vcpus < 1:
            return self._error(422, "vcpus must be >= 1")

        vm = {"id": f"vm-{len(vms) + 1}", "name": name, "vcpus": vcpus}
        vms[vm["id"]] = vm
        self._json(201, vm)  # 201 Created

    # -----------------------------------------------------------------------
    # GET /vms/{id}  -> path parameter via string slicing (no named params).
    # -----------------------------------------------------------------------
    def get_vm(self, vm_id: str) -> None:
        if vm_id == "" or "/" in vm_id:
            return self._error(400, "expected /vms/{id}")
        vm = vms.get(vm_id)
        if vm is None:
            return self._error(404, "vm not found")
        self._json(200, vm)

    # Quieter logs (default logs every request line to stderr). Optional.
    def log_message(self, fmt: str, *args) -> None:
        pass


def main() -> None:
    # ThreadingHTTPServer handles each request in its own thread, so one slow
    # request doesn't block the rest (the plain HTTPServer is single-threaded).
    server = ThreadingHTTPServer(("localhost", 8080), Handler)
    print("py-std server on http://localhost:8080")
    server.serve_forever()


if __name__ == "__main__":
    main()
