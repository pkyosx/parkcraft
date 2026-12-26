"""A proxy in front of the public port, for drill.sh: proxy.py <certificate> <key> <file with how>
The file names what it does wrong, or is empty."""
import http.client, http.server, ssl, sys

certificate, key, how = sys.argv[1:]


class Proxy(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        wrong = open(how).read().strip()
        given = self.headers.get("X-Forwarded-For")
        callers = {"believes": given, "nobody": None}.get(wrong, f"{given}, 192.0.2.10" if given else "192.0.2.10")
        back = http.client.HTTPConnection("127.0.0.1", 18742 if wrong == "inside" else 18744, timeout=20)
        back.putrequest("GET", self.path, skip_host=True, skip_accept_encoding=True)
        back.putheader("Host", "127.0.0.1:18744" if wrong == "host" else self.headers["Host"])
        for scheme in {"twice": ["http", "https"], "plain": ["http"]}.get(wrong, ["https"]):
            back.putheader("X-Forwarded-Proto", scheme)
        if callers:
            back.putheader("X-Forwarded-For", callers)
        back.endheaders()
        answer = back.getresponse()
        body = answer.read()
        self.send_response(answer.status)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


server = http.server.ThreadingHTTPServer(("127.0.0.1", 443), Proxy)
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
context.load_cert_chain(certificate, key)
server.socket = context.wrap_socket(server.socket, server_side=True)
server.serve_forever()
