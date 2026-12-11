#!/usr/bin/env python3
"""Security checks against the running local stack (spec 031, issue #92; NFR3, NFR6, AGENTS.md section 6).

Attacks the app the way an outsider, a passenger and a token forger would, and expects every attempt
to be refused. Standard library only. Local stack only: it creates test accounts and one ticket.

    python3 deploy/security-check.py --env-file deploy/.env

The Core allows 5 sign-ups and 30 sign-ins per address every 15 minutes (in memory). Restart the Core
container before repeating the run. No password, cookie or token is printed.
"""
import argparse
import base64
import hashlib
import hmac
import http.cookiejar
import json
import os
import socket
import ssl
import sys
import time
import urllib.error
import urllib.request
import uuid

BASE = "https://localhost:8443"
TICKETING = "http://localhost:5001"
NOTIFICATION = "http://localhost:8082"
TLS = ssl._create_unverified_context()  # local self-signed certificate only
results = []


def check(area, name, passed, seen=""):
    results.append(bool(passed))
    print(f"{'PASS' if passed else 'FAIL'}  {area:<14} {name}" + (f"  [{seen}]" if seen != "" else ""), flush=True)


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(
            urllib.request.HTTPSHandler(context=TLS), urllib.request.HTTPCookieProcessor(self.jar))
        self.csrf = ""

    def call(self, method, path, body=None, headers=None, base=BASE, origin=BASE, csrf=None, raw=None):
        data = raw if raw is not None else (None if body is None else json.dumps(body).encode())
        request = urllib.request.Request(base + path, data=data, method=method)
        if data is not None:
            request.add_header("Content-Type", "application/json")
        if method != "GET":
            if origin:
                request.add_header("Origin", origin)
            token = self.csrf if csrf is None else csrf
            if token:
                request.add_header("X-CSRF-Token", token)
        for key, value in (headers or {}).items():
            request.add_header(key, value)
        try:
            response = self.opener.open(request, timeout=15)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            text = response.read().decode("utf-8", "replace")
            try:
                return response.status, json.loads(text), response.headers
            except ValueError:
                return response.status, text, response.headers

    def refresh(self):
        self.csrf = self.call("GET", "/api/auth/csrf")[1]["csrf_token"]

    def cookie(self):
        return next((c.value for c in self.jar if c.name == "__Host-metro_session"), "")

    def login(self, email, password):
        self.refresh()
        status, body, headers = self.call("POST", "/api/auth/login", {"email": email, "password": password})
        if status == 200:
            self.refresh()
        return status, body, headers


def b64(data):
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode()


def token(secret, role="STAFF", algorithm="HS256", expires=300, drop=()):
    claims = {"sub": str(uuid.uuid4()), "role": role, "exp": int(time.time()) + expires}
    for name in drop:
        claims.pop(name)
    signed = b64(json.dumps({"alg": algorithm, "typ": "JWT"}).encode()) + "." + b64(json.dumps(claims).encode())
    signature = "" if algorithm == "none" else b64(hmac.new(secret.encode(), signed.encode(), hashlib.sha256).digest())
    return {"Authorization": f"Bearer {signed}.{signature}"}


def read_env(path):
    values = dict(os.environ)
    if path:
        with open(path, encoding="utf-8") as handle:
            for line in handle:
                if "=" in line and not line.lstrip().startswith("#"):
                    key, value = line.strip().split("=", 1)
                    values[key] = value.strip("'\"")
    return values


def core_answers(address):
    """macOS uses port 5000 for AirPlay, so an open port only counts when the Core is behind it."""
    try:
        return b'"status"' in urllib.request.urlopen(f"http://{address}:5000/health", timeout=3).read()
    except (OSError, ValueError):
        return False


def signup(client, email, password, **extra):
    client.refresh()
    return client.call("POST", "/api/auth/signup", {"email": email, "password": password, **extra})


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--env-file", help="compose env file with AUTH_STAFF_* and JWT_SECRET")
    env = read_env(parser.parse_args().env_file)
    if not all(env.get(k) for k in ("AUTH_STAFF_EMAIL", "AUTH_STAFF_PASSWORD", "JWT_SECRET")):
        raise SystemExit("Set AUTH_STAFF_EMAIL, AUTH_STAFF_PASSWORD and JWT_SECRET (see deploy/.env.example)")
    anonymous = Client()
    email_a, email_b = (f"sec-{uuid.uuid4().hex[:10]}@example.test" for _ in range(2))
    password = "Sec-" + uuid.uuid4().hex
    some_id = str(uuid.uuid4())

    # Authentication and sessions (FR1)
    a = Client()
    status, _, _ = signup(a, email_a, "short")
    check("Authentication", "password under 15 characters refused", status == 400, status)
    status, _, _ = signup(a, email_a, password, role="STAFF")
    check("Authentication", "sign-up cannot ask for the STAFF role (MI-05)", status == 400, status)
    first = signup(a, email_a, password)
    again = signup(a, email_a, "Other-" + uuid.uuid4().hex)
    check("Authentication", "signing up an existing email answers the same", first[:2] == again[:2], first[0])
    status, unknown, _ = a.call("POST", "/api/auth/login", {"email": f"no-{some_id}@example.test", "password": password})
    status2, wrong, _ = a.call("POST", "/api/auth/login", {"email": email_a, "password": password + "x"})
    check("Authentication", "unknown email and wrong password answer the same", (status, unknown) == (status2, wrong) and status == 401, status)
    status, _, _ = a.call("POST", "/api/auth/login", {"email": "' OR '1'='1' --@x.pt", "password": "' OR '1'='1"})
    check("Injection", "SQL in the sign-in form", status == 401, status)
    before = a.cookie()
    status, session, headers = a.login(email_a, password)
    check("Authentication", "the repeated sign-up did not change the password or role", status == 200 and session["role"] == "PASSENGER", status)
    flags = headers.get("Set-Cookie", "")
    check("Session", "cookie is __Host-, Secure, HttpOnly and SameSite", flags.startswith("__Host-") and all(f in flags for f in ("Secure", "HttpOnly", "SameSite=Lax", "Path=/")) and "Domain" not in flags)
    check("Session", "session id changes at sign-in (fixation)", before and before != a.cookie())
    check("Session", "session answers are not cached", "no-store" in a.call("GET", "/api/auth/session")[2].get("Cache-Control", ""))

    b = Client()
    signup(b, email_b, password)
    b.login(email_b, password)
    staff = Client()
    status, session, _ = staff.login(env["AUTH_STAFF_EMAIL"], env["AUTH_STAFF_PASSWORD"])
    if status != 200 or session.get("role") != "STAFF":
        raise SystemExit(f"Staff sign-in failed ({status}). Restart the Core container if it is 429.")

    # Authorisation by role, on the server
    protected = [("GET", "/api/ticketing/tickets/me"), ("POST", "/api/ticketing/tickets"), ("GET", "/api/ticketing/validations"),
                 ("POST", "/api/ticketing/validations"), ("GET", "/api/notification/subscriptions"), ("PUT", "/api/notification/preferences"),
                 ("GET", "/api/notification/notifications"), ("GET", "/api/staff/network/lines"), ("POST", "/api/staff/network/stops"),
                 ("POST", f"/api/trips/{some_id}/delays"), ("POST", f"/api/trips/{some_id}/disruptions"), ("POST", f"/api/disruptions/{some_id}/resolve")]
    seen = {anonymous.call(m, p, None if m == "GET" else {})[0] for m, p in protected}
    check("Authorisation", f"{len(protected)} protected routes without a session", seen == {401}, seen)
    staff_only = [(m, p) for m, p in protected if "staff" in p or "validations" in p or "trips" in p or "disruptions" in p]
    seen = {a.call(m, p, None if m == "GET" else {})[0] for m, p in staff_only}
    check("Authorisation", f"passenger on {len(staff_only)} staff routes", seen == {403}, seen)
    seen = {staff.call(m, p, None if m == "GET" else {})[0] for m, p in protected[:2] + protected[4:7]}
    check("Authorisation", "staff on passenger routes", seen == {403}, seen)

    # CSRF
    order = {"ticket_type_id": next(t["id"] for t in anonymous.call("GET", "/api/ticketing/ticket-types")[1] if t["code"] == "T2")}
    key = {"Idempotency-Key": str(uuid.uuid4())}
    tries = {"no token": a.call("POST", "/api/ticketing/tickets", order, key, csrf="none")[0],
             "another session's token": a.call("POST", "/api/ticketing/tickets", order, key, csrf=b.csrf)[0],
             "another Origin": a.call("POST", "/api/ticketing/tickets", order, key, origin="https://evil.example")[0],
             "no Origin": a.call("POST", "/api/ticketing/tickets", order, key, origin="")[0]}
    check("CSRF", "purchase with " + ", ".join(tries), set(tries.values()) == {403}, set(tries.values()))
    headers = anonymous.call("GET", "/api/lines", headers={"Origin": "https://evil.example"})[2]
    check("CSRF", "no CORS permission for other sites", headers.get("Access-Control-Allow-Origin") is None)

    # One passenger against another
    status, ticket, _ = a.call("POST", "/api/ticketing/tickets", order, key)
    check("Isolation", "passenger A buys a ticket", status == 201, status)
    status, stolen, _ = b.call("POST", "/api/ticketing/tickets", order, key)
    check("Isolation", "B reusing A's Idempotency-Key never gets A's ticket", ticket["id"] not in json.dumps(stolen), status)
    check("Isolation", "B does not see A's ticket", ticket["id"] not in json.dumps(b.call("GET", "/api/ticketing/tickets/me?user_id=" + session["user_id"])[1]))
    line = anonymous.call("GET", "/api/lines")[1][0]["id"]
    _, followed, _ = a.call("POST", "/api/notification/subscriptions", {"target_type": "LINE", "target_id": line})
    status, _, _ = b.call("DELETE", f"/api/notification/subscriptions/{followed['id']}")
    kept = followed["id"] in json.dumps(a.call("GET", "/api/notification/subscriptions")[1])
    check("Isolation", "B cannot remove A's subscription", status in (403, 404) and kept, status)
    status, _, _ = a.call("POST", "/api/notification/subscriptions", {"target_type": "LINE", "target_id": line, "user_id": some_id})
    check("Isolation", "user_id in the body is refused", status == 400, status)

    # Forged service tokens, straight at the internal services
    path, secret = f"/api/validations?ticket_id={some_id}", env["JWT_SECRET"]
    forged = {"no signature (alg none)": token(secret, algorithm="none"), "another key": token("x" * 32),
              "published example key": token("change-me-local-only"), "expired": token(secret, expires=-60),
              "without exp": token(secret, drop=("exp",)), "without sub": token(secret, drop=("sub",)), "invented role": token(secret, role="ADMIN")}
    seen = {name: anonymous.call("GET", path, headers=head, base=TICKETING)[0] for name, head in forged.items()}
    check("Token", "Ticketing: " + ", ".join(seen), set(seen.values()) == {401}, set(seen.values()))
    seen = {anonymous.call("GET", "/api/notifications", headers={**head}, base=NOTIFICATION)[0] for head in forged.values()}
    check("Token", "Notification refuses the same tokens", seen == {401}, seen)
    check("Token", "passenger token on a staff route", anonymous.call("GET", path, headers=token(secret, role="PASSENGER"), base=TICKETING)[0] == 403)

    # Input
    payloads = ["' OR '1'='1", "1; DROP TABLE users;--", "../../etc/passwd", "%00", "<script>alert(1)</script>"]
    # "../.." leaves /api, so the proxy answers the public home page: fine, as long as it is that page.
    seen = set()
    for payload in payloads:
        for route, suffix in (("trips", ""), ("lines", "/stops"), ("stops", "/schedules?date=2026-12-11")):
            status, body, _ = anonymous.call("GET", f"/api/{route}/{urllib.request.quote(payload, safe='')}{suffix}")
            seen.add("home page" if status == 200 and "<title>MetroIsJustABus</title>" in str(body) else status)
    check("Injection", "SQL, path and HTML in public routes", seen <= {400, 404, "home page"}, seen)
    check("Injection", "the users table is still there", a.call("GET", "/api/auth/session")[0] == 200)
    status, _, _ = a.call("POST", "/api/ticketing/tickets", raw=b'{"ticket_type_id":"' + b"a" * 20000 + b'"}', headers={"Idempotency-Key": some_id})
    check("Input", "oversized body at the Core", status == 400, status)
    status, _, _ = anonymous.call("POST", "/api/tickets", raw=b'{"ticket_type_id":"' + b"a" * 20000 + b'"}', base=TICKETING,
                                  headers={"Idempotency-Key": some_id, **token(secret, role="PASSENGER")})
    check("Input", "oversized body at Ticketing", status == 400, status)
    returned = anonymous.call("GET", "/health", headers={"X-Request-ID": "x" * 4000})[2].get("X-Request-ID", "")
    check("Input", "huge X-Request-ID replaced", 0 < len(returned) <= 128, len(returned))

    # What the browser and the network see
    for path in ("/", "/api/lines"):
        headers = anonymous.call("GET", path)[2]
        policy = headers.get("Content-Security-Policy", "")
        check("Headers", f"CSP, nosniff, frame and referrer on {path}", "script-src 'self';" in policy and "frame-ancestors 'none'" in policy
              and headers.get("X-Content-Type-Options") == "nosniff" and headers.get("X-Frame-Options") == "DENY" and headers.get("Referrer-Policy"))
    check("Headers", "server software not announced", anonymous.call("GET", "/")[2].get("Server") is None)
    seen = {anonymous.call(m, p, None if m == "GET" else {})[0] for m, p in (("GET", "/ticketing/api/validations"), ("POST", "/ticketing/api/tickets"), ("PUT", f"/ticketing/api/occupancy/{some_id}/adjustment"))}
    check("Network", "proxy only exposes Ticketing's public occupancy", seen == {404}, seen)
    try:
        address = [i[4][0] for i in socket.getaddrinfo(socket.gethostname(), None, socket.AF_INET) if not i[4][0].startswith("127.")]
    except OSError:
        address = []
    if address:
        opened = []
        for port in (5000, 5001, 5672, 8080, 8082, 15672):
            with socket.socket() as probe:
                probe.settimeout(1)
                if probe.connect_ex((address[0], port)) == 0 and not (port == 5000 and not core_answers(address[0])):
                    opened.append(port)
        check("Network", "internal ports closed to other machines", not opened, opened or "none open")
    else:
        print("SKIP  Network        internal ports: this machine's LAN address was not found")

    # Brute force and sign-out, last because they use up the limits
    guess = Client()
    guess.refresh()
    codes = [guess.call("POST", "/api/auth/login", {"email": email_b, "password": f"wrong-{i}"})[0] for i in range(7)]
    check("Brute force", "repeated wrong passwords for one account are blocked", codes.count(429) >= 1 and 200 not in codes, codes)
    old = a.cookie()
    status, _, _ = a.call("POST", "/api/auth/logout", {})
    status2, _, _ = anonymous.call("GET", "/api/auth/session", headers={"Cookie": f"__Host-metro_session={old}"})
    check("Session", "the old cookie is useless after sign-out", (status, status2) == (204, 401), (status, status2))

    print(f"\n{sum(results)}/{len(results)} checks passed")
    sys.exit(0 if all(results) else 1)


if __name__ == "__main__":
    main()
