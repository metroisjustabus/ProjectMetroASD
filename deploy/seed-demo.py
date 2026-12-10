#!/usr/bin/env python3
"""Fill a running stack with the demo data of docs/seed (spec 018, DS-05…DS-07).

Uses only the public REST APIs, like the WebApp (AGENTS.md 3.1), so it can run against the
local Docker stack or the development VM. Running it again changes nothing that is already there:
disruptions already open are kept (409), ticket purchases reuse a fixed Idempotency-Key (NFR3)
and occupancy adjustments are absolute values.

    python3 deploy/seed-demo.py --env-file deploy/.env            # today, https://localhost:8443
    python3 deploy/seed-demo.py --env-file deploy/.env --date 2026-12-09

Needs AUTH_STAFF_EMAIL, AUTH_STAFF_PASSWORD and JWT_SECRET (environment or --env-file).
Optional: DEMO_PASSENGER_EMAIL, DEMO_PASSENGER_PASSWORD (a password is generated and printed
when it is missing). Standard library only.
"""

import argparse
import base64
import datetime
import hashlib
import hmac
import http.cookiejar
import json
import os
import secrets
import ssl
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from zoneinfo import ZoneInfo

# docs/seed/02 "Cenários de demo (dia D)". The delay uses the staff delay route of spec 027.
DISRUPTIONS = [
    {"line": "L1", "direction": "OUTBOUND", "departure": "08:30", "type": "DELAY", "minutes": 10,
     "description": "Demo: trânsito intenso (docs/seed/02)"},
    {"line": "L2", "direction": "OUTBOUND", "departure": "09:00", "type": "CANCELLATION",
     "description": "Demo: viagem suprimida (docs/seed/02)"},
    {"line": "L2", "direction": "OUTBOUND", "departure": "17:00", "type": "DIVERSION", "to": "L1",
     "description": "Demo: viagem desviada para a Linha Azul (docs/seed/02)"},
]

# docs/seed/04 "trip_occupancy (dia D)": manual_adjustment per trip.
OCCUPANCY = [
    {"line": "L1", "direction": "OUTBOUND", "departure": "08:00", "adjustment": 25},
    {"line": "L1", "direction": "OUTBOUND", "departure": "08:30", "adjustment": 55},
    {"line": "L3", "direction": "INBOUND", "departure": "18:00", "adjustment": 75},
]


class ApiError(Exception):
    def __init__(self, status, body):
        super().__init__(f"HTTP {status}: {body[:200]}")
        self.status = status


def read_env_file(path):
    values = {}
    if not path:
        return values
    with open(path, encoding="utf-8") as handle:
        for line in handle:
            line = line.strip()
            if line and not line.startswith("#") and "=" in line:
                key, value = line.split("=", 1)
                values[key.strip()] = value.strip().strip('"').strip("'")
    return values


class Client:
    """A browser-like session on the Core: cookie, CSRF token and Origin (spec 010)."""

    def __init__(self, base, context):
        self.base = base.rstrip("/")
        self.csrf = None
        handlers = [urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()),
                    urllib.request.HTTPSHandler(context=context)]
        self.opener = urllib.request.build_opener(*handlers)

    def request(self, method, path, body=None, headers=None, base=None):
        data = None if body is None else json.dumps(body).encode()
        request = urllib.request.Request((base or self.base) + path, data=data, method=method)
        request.add_header("Accept", "application/json")
        if data is not None:
            request.add_header("Content-Type", "application/json")
        if method != "GET" and base is None:
            request.add_header("Origin", self.base)
            if self.csrf:
                request.add_header("X-CSRF-Token", self.csrf)
        for key, value in (headers or {}).items():
            request.add_header(key, value)
        for attempt in range(3):  # bounded retries with backoff (NFR2)
            try:
                with self.opener.open(request, timeout=10) as response:
                    raw = response.read().decode() or "null"
                    return json.loads(raw)
            except urllib.error.HTTPError as error:
                text = error.read().decode(errors="replace")
                if error.code >= 500 and attempt < 2:
                    time.sleep(1 + attempt)
                    continue
                raise ApiError(error.code, text) from None
            except urllib.error.URLError:
                if attempt == 2:
                    raise
                time.sleep(1 + attempt)
        return None

    def refresh_csrf(self):
        self.csrf = self.request("GET", "/api/auth/csrf")["csrf_token"]

    def login(self, email, password):
        self.refresh_csrf()
        self.request("POST", "/api/auth/login", {"email": email, "password": password})
        self.refresh_csrf()  # the session after login has its own token
        return self.request("GET", "/api/auth/session")


def staff_token(secret, user_id):
    """Short-lived HS256 token with the claims the Core sends to Ticketing (sub, role, exp)."""
    def encode(part):
        return base64.urlsafe_b64encode(json.dumps(part, separators=(",", ":")).encode()).rstrip(b"=")
    signing_input = encode({"alg": "HS256", "typ": "JWT"}) + b"." + encode(
        {"sub": user_id, "role": "STAFF", "exp": int(time.time()) + 300})
    signature = hmac.new(secret.encode(), signing_input, hashlib.sha256).digest()
    return (signing_input + b"." + base64.urlsafe_b64encode(signature).rstrip(b"=")).decode()


class Network:
    def __init__(self, client, date):
        self.client = client
        self.date = date
        self.lines = {line["code"]: line for line in client.request("GET", "/api/lines")}
        self.trips = {}

    def trip(self, line, direction, departure):
        if line not in self.trips:
            query = urllib.parse.urlencode({"date": self.date, "line_id": self.lines[line]["id"]})
            self.trips[line] = self.client.request("GET", f"/api/trips?{query}")
        for trip in self.trips[line]:
            if trip["direction"] == direction and trip["departure_time"].startswith(departure):
                return trip
        return None


def label(item):
    return f"{item['line']} {item['direction']} {item['departure']}"


def seed_disruptions(staff, network):
    for item in DISRUPTIONS:
        trip = network.trip(item["line"], item["direction"], item["departure"])
        if not trip:
            print(f"  - {label(item)}: no trip on {network.date} (day type timetable), skipped")
            continue
        stops = staff.request("GET", f"/api/trips/{trip['id']}/stop-schedules")["stops"]
        if not stops:
            print(f"  - {label(item)}: trip has no stop schedules, skipped")
            continue
        if item["type"] == "DELAY":
            # Spec 027 DE-04: the same total delay again answers 200 and changes nothing.
            body = {"first_stop_schedule_id": stops[0]["id"], "delay_minutes": item["minutes"],
                    "description": item["description"]}
            try:
                staff.request("POST", f"/api/trips/{trip['id']}/delays", body)
                print(f"  ✓ {label(item)}: delayed {item['minutes']} min")
            except ApiError as error:
                if error.status != 409:
                    raise
                print(f"  = {label(item)}: {trip['status'].lower()}, delay not applied")
            continue
        body = {"type": item["type"], "description": item["description"],
                "first_stop_schedule_id": stops[0]["id"]}
        if "to" in item:
            destination = network.lines[item["to"]]["id"]
            served = {stop["id"] for stop in staff.request("GET", f"/api/lines/{destination}/stops")}
            body["destination_line_id"] = destination
            # The diverted bus skips the stops the destination line does not serve.
            body["omitted_stop_schedule_ids"] = [stop["id"] for stop in stops if stop["stop_id"] not in served]
        try:
            staff.request("POST", f"/api/trips/{trip['id']}/disruptions", body)
            print(f"  ✓ {label(item)}: {item['type'].lower()}")
        except ApiError as error:
            if error.status != 409:
                raise
            print(f"  = {label(item)}: already {trip['status'].lower()}")


def seed_occupancy(staff, network, ticketing_url, secret, staff_id, context):
    headers = {"Authorization": f"Bearer {staff_token(secret, staff_id)}"}
    for item in OCCUPANCY:
        trip = network.trip(item["line"], item["direction"], item["departure"])
        if not trip:
            print(f"  - {label(item)}: no trip on {network.date} (day type timetable), skipped")
            continue
        try:
            result = staff.request("PUT", f"/api/occupancy/{trip['id']}/adjustment",
                                   {"manual_adjustment": item["adjustment"]}, headers, base=ticketing_url)
        except (ApiError, urllib.error.URLError) as error:
            print(f"  ! {label(item)}: Ticketing unavailable ({error}); continuing")
            return
        print(f"  ✓ {label(item)}: {result.get('current_occupancy')} / {result.get('max_capacity')} "
              f"({result.get('status')})")


def seed_passenger(base, context, email, password):
    passenger = Client(base, context)
    try:
        session = passenger.login(email, password)
    except ApiError as error:
        if error.status != 401:
            raise
        # First run: create the account (public sign-up is limited per IP, so only when needed).
        passenger.request("POST", "/api/auth/signup", {"email": email, "password": password})
        try:
            session = passenger.login(email, password)
        except ApiError as retry:
            if retry.status == 401:
                raise SystemExit(f"{email} exists with another password: set DEMO_PASSENGER_PASSWORD") from None
            raise
    if session.get("role") != "PASSENGER":
        raise SystemExit(f"{email} is not a passenger account")
    print(f"  ✓ signed in as {email}")
    types = passenger.request("GET", "/api/ticketing/ticket-types")
    for ticket_type in types:
        # Fixed key per passenger and type: a second run returns the same ticket (NFR3, AM-04).
        key = "seed-demo-" + hashlib.sha256(f"{email}/{ticket_type['id']}".encode()).hexdigest()[:40]
        try:
            ticket = passenger.request("POST", "/api/ticketing/tickets", {"ticket_type_id": ticket_type["id"]},
                                       {"Idempotency-Key": key})
            print(f"  ✓ {ticket_type['name']}: {ticket.get('status', 'bought')}")
        except ApiError as error:
            print(f"  ! {ticket_type['name']}: {error}")
    wallet = passenger.request("GET", "/api/ticketing/tickets/me")
    print(f"  wallet has {len(wallet)} ticket(s)")


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--env-file", help="compose env file with AUTH_STAFF_* and JWT_SECRET")
    parser.add_argument("--base", help="WebApp/Core HTTPS origin (default https://$PUBLIC_HOST:8443)")
    parser.add_argument("--ticketing-url", default="http://localhost:5001")
    parser.add_argument("--date", help="service date D (default: today in Europe/Lisbon)")
    parser.add_argument("--insecure", action="store_true",
                        help="do not verify TLS (always on for localhost: Caddy's local CA)")
    args = parser.parse_args()

    env = {**read_env_file(args.env_file), **os.environ}
    base = args.base or f"https://{env.get('PUBLIC_HOST') or 'localhost'}:8443"
    date = args.date or datetime.datetime.now(ZoneInfo("Europe/Lisbon")).date().isoformat()
    missing = [k for k in ("AUTH_STAFF_EMAIL", "AUTH_STAFF_PASSWORD", "JWT_SECRET") if not env.get(k)]
    if missing:
        raise SystemExit("Missing " + ", ".join(missing) + " (environment or --env-file)")

    context = ssl.create_default_context()
    if args.insecure or urllib.parse.urlparse(base).hostname in ("localhost", "127.0.0.1"):
        context.check_hostname = False
        context.verify_mode = ssl.CERT_NONE

    print(f"Demo data for {date} on {base}")
    staff = Client(base, context)
    session = staff.login(env["AUTH_STAFF_EMAIL"], env["AUTH_STAFF_PASSWORD"])
    if session.get("role") != "STAFF":
        raise SystemExit("The staff credentials did not open a STAFF session")
    network = Network(staff, date)

    print("Disruptions (docs/seed/02):")
    seed_disruptions(staff, network)
    print("Occupancy (docs/seed/04):")
    seed_occupancy(staff, network, args.ticketing_url.rstrip("/"), env["JWT_SECRET"], session["user_id"], context)

    email = env.get("DEMO_PASSENGER_EMAIL") or "passageiro.demo@metro.local"
    password = env.get("DEMO_PASSENGER_PASSWORD")
    if not password:
        password = secrets.token_urlsafe(18)
        print(f"Passenger password (generated, dev only): {password}")
    print("Passenger and tickets (docs/seed/03):")
    seed_passenger(base, context, email, password)
    print("Done.")


if __name__ == "__main__":
    try:
        main()
    except ApiError as error:
        hint = " (auth rate limit: wait a few minutes)" if error.status == 429 else ""
        sys.exit(f"Failed: {error}{hint}")
    except urllib.error.URLError as error:
        sys.exit(f"Failed: {error}")
