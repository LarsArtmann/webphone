#!/usr/bin/env python3
"""Fully automated WORKFLOW frontend E2E: a real headless Chromium drives
the real UI over a self-booted webphone binary.

Distinct from the two existing browser-touching tools: webphone-smoke.py
is HTTP black-box (no DOM, no JS), and ui-capture.py shoots SURFACES for
human eyes (local-only by budget decision). This harness CLICKS: the
login front door form, tab navigation without reload, the composer send,
a LIVE inbound webhook appearing through SSE->morph in the open page,
thread flags, snippet fills, contacts CRUD through the real forms, the
language cookie, the styled 404, the command palette, and the island's
cascade (generic classes scoped to .island; the body-level live dot styled).
DOM assertions only; the optional --shots DIR mode saves the voicemail
UI (chip, row toggle, Mark all read pill) for the owner's eyes.

Run inside the browser shell (the PYSEL dance):

    nix shell nixpkgs#chromium nixpkgs#chromedriver \\
      nixpkgs#python312.withPackages(ps: [ ps.selenium ]) \\
      --command python3 scripts/workflow-e2e.py [--bin /tmp/webphone-bin]

Verdict lines are printed per journey and tallied ("workflow e2e: N
passed, M failed"); counts are always the tally, never hardcoded.
"""

from __future__ import annotations

import argparse
import http.cookiejar
import json
import os
import re
import shutil
import socket
import socketserver
import sqlite3
import subprocess  # nosec B404 - deliberately spawns the local webphone binary under test
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from collections.abc import Callable

TIMEOUT = 10


class Check:
    def __init__(self) -> None:
        self.failures: list[str] = []
        self.passed = 0

    def ok(self, name: str, condition: bool, detail: str = "") -> bool:
        if condition:
            self.passed += 1
            print(f"  [ok]   {name}")
        else:
            self.failures.append(f"{name}: {detail}")
            print(f"  [FAIL] {name}: {detail}")
        return condition


def free_port() -> int:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def multipart_body(fields: list[tuple[str, str]]) -> tuple[bytes, str]:
    boundary = "----webphoneworkflowboundary"
    parts = []
    for name, value in fields:
        parts.append(
            (
                f"--{boundary}\r\n"
                f'Content-Disposition: form-data; name="{name}"\r\n\r\n'
                f"{value}\r\n"
            ).encode()
        )
    parts.append(f"--{boundary}--\r\n".encode())
    return b"".join(parts), f"multipart/form-data; boundary={boundary}"


def boot(
    binary: str,
    workdir: str,
    config: dict | None = None,
    env_extra: dict | None = None,
    port: int | None = None,
) -> tuple[subprocess.Popen, str, str, Callable[[], None]]:
    """Boot the binary on a fresh port + datadir; returns (proc, base,
    datadir, stop). config (maps the env cannot carry: auth.users,
    identities) is written to a JSON file pointed at via WEBPHONE_CONFIG;
    env_extra rides the environment verbatim. port pins the listen port
    when the caller needs it BEFORE boot (the passkey rp_origins must
    carry the real origin, port included)."""
    if port is None:
        port = free_port()
    datadir = f"{workdir}/data-{port}"
    env = dict(os.environ)
    env.update(
        {
            "WEBPHONE_ADDR": f"127.0.0.1:{port}",
            "WEBPHONE_DATA_DIR": datadir,
            "WEBPHONE_GATEWAY__WEBHOOK_SECRET": "test-secret",  # nosec B105 - fixture secret for the self-booted test server
        }
    )
    if config is not None:
        config_path = f"{workdir}/config-{port}.json"
        with open(config_path, "w", encoding="utf-8") as handle:
            json.dump(config, handle)
        env["WEBPHONE_CONFIG"] = config_path
    if env_extra:
        env.update(env_extra)
    proc = subprocess.Popen(  # nosec B603 - argv-list (no shell) launch of the local binary under test
        [binary], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
    )
    base = f"http://127.0.0.1:{port}"
    deadline = time.monotonic() + TIMEOUT * 2
    while time.monotonic() < deadline:
        try:
            urllib.request.urlopen(base + "/healthz", timeout=1).read()  # nosec B310 - readiness probe of the local server under test
            break
        except OSError:
            time.sleep(0.1)
    else:
        proc.kill()
        raise RuntimeError("workflow e2e: server did not become ready")

    def stop() -> None:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()

    return proc, base, datadir, stop


class Seed:
    """HTTP-side seeding: a session via the login API, threads via the
    composer + inbound hooks, one snippet, one contact. Returns the
    session cookie for the browser to inherit."""

    def __init__(self, base: str) -> None:
        self.base = base
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(
            urllib.request.HTTPCookieProcessor(self.jar)
        )
        self.csrf = ""

    def request(
        self, method: str, path: str, body: bytes | None = None, ctype: str = ""
    ) -> tuple[int, bytes]:
        req = urllib.request.Request(self.base + path, data=body, method=method)
        if self.csrf and method not in ("GET", "HEAD"):
            req.add_header("X-CSRF-Token", self.csrf)
        if ctype:
            req.add_header("Content-Type", ctype)
        try:
            with self.opener.open(req, timeout=TIMEOUT) as resp:
                return resp.status, resp.read()
        except urllib.error.HTTPError as err:
            return err.code, err.read()

    def login(self) -> None:
        _, page = self.request("GET", "/login")
        match = re.search(
            r'name="csrf-token" content="([^"]+)"', page.decode("utf-8", "replace")
        )
        if match:
            self.csrf = match.group(1)
        status, _ = self.request(
            "POST",
            "/api/session",
            json.dumps({"extension": "1001", "password": "pw"}).encode(),  # nosec B105 - fixture credential for the self-booted test server
            "application/json",
        )
        if status != 201:
            raise RuntimeError(f"seed login: {status}")
        _, body = self.request("GET", "/api/csrf")
        self.csrf = json.loads(body)["token"]

    def send(self, to: str, body: str) -> None:
        form, ctype = multipart_body([("to", to), ("body", body)])
        status, _ = self.request("POST", "/messages/send", form, ctype)
        if status != 200:
            raise RuntimeError(f"seed send to {to}: {status}")

    def hook_inbound(self, sender: str, body: str) -> None:
        payload = json.dumps({"owner": "1001", "from": sender, "body": body}).encode()
        req = urllib.request.Request(
            self.base + "/hooks/message", data=payload, method="POST"
        )
        req.add_header("Content-Type", "application/json")
        req.add_header("Authorization", "Bearer test-secret")  # nosec B105 - fixture secret for the self-booted test server
        with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:  # nosec B310 - webhook call against the local server under test
            if resp.status != 202:
                raise RuntimeError(f"seed hook: {resp.status}")

    def save_snippet(self, body: str) -> None:
        from urllib.parse import urlencode

        status, _ = self.request(
            "POST",
            "/snippets/save",
            urlencode({"body": body, "quick": "1"}).encode(),
            "application/x-www-form-urlencoded",
        )
        if status != 200:
            raise RuntimeError(f"seed snippet: {status}")

    def save_contact(self, name: str, number: str) -> None:
        from urllib.parse import urlencode

        status, _ = self.request(
            "POST",
            "/contacts/save",
            urlencode({"name": name, "number": number}).encode(),
            "application/x-www-form-urlencoded",
        )
        if status != 200:
            raise RuntimeError(f"seed contact: {status}")


def make_driver(insecure_origin: str = ""):
    from selenium import webdriver

    options = webdriver.ChromeOptions()
    for candidate in ("chromium", "chromium-browser", "google-chrome"):
        found = shutil.which(candidate)
        if found:
            options.binary_location = found
            break
    options.add_argument("--headless=new")
    options.add_argument("--no-sandbox")
    options.add_argument("--disable-dev-shm-usage")
    options.add_argument("--window-size=1280,900")
    # The passkey ceremonies need a DOMAIN origin (WebAuthn rejects IP
    # rp_ids): map webphone.test onto the loopback server inside the
    # browser only — no /etc/hosts, no TLS front needed for the journey.
    options.add_argument("--host-resolver-rules=MAP webphone.test 127.0.0.1")
    if insecure_origin:
        # ...and a SECURE context: http://webphone.test:<port> is not one
        # by default, and navigator.credentials is undefined without it.
        # Grant it for exactly this origin (port included) — nothing else.
        options.add_argument(
            f"--unsafely-treat-insecure-origin-as-secure={insecure_origin}"
        )
    driver_path = shutil.which("chromedriver")
    service = (
        webdriver.ChromeService(executable_path=driver_path) if driver_path else None
    )
    return webdriver.Chrome(options=options, service=service)


def wait(driver, predicate, timeout: float = TIMEOUT):
    from selenium.webdriver.support.ui import WebDriverWait

    return WebDriverWait(driver, timeout).until(predicate)


def journey_login_front_door(driver, base: str, c: Check) -> None:
    driver.get(base + "/login")
    wait(driver, lambda d: d.find_elements("css selector", "#login-form"))
    # With the identity layer on, the extension form is the break-glass
    # lifeline one disclosure away — open it before filling.
    disclosures = driver.find_elements("css selector", "details > summary")
    if disclosures:
        disclosures[0].click()
    # Number-first lines (owner ruling 2026-12-02): the form takes the
    # line's NUMBER, the server resolves it to the registering extension
    # and the shell shows the number alone.
    driver.find_element("css selector", "#ext").send_keys("+49 30 1110001")
    driver.find_element("css selector", "#pass").send_keys("pw")
    driver.find_element("css selector", "#login-btn").click()
    wait(driver, lambda d: d.current_url.rstrip("/") == base)
    pills = driver.find_elements("css selector", ".wp-signed-in-did")
    pill = pills[0].text.strip() if pills else ""
    c.ok(
        "J1 login by number binds the line and the header shows the number",
        pill == "+49 30 1110001",
        f"pill={pill[:80]!r}",
    )
    c.ok(
        "J1 login lands on the shell",
        bool(driver.find_elements("css selector", "#reg-status")),
        f"url={driver.current_url}",
    )
    c.ok(
        "J1 nav renders",
        bool(driver.find_elements("css selector", "a.wp-nav-link")),
        "no nav links",
    )


TABS = [
    ("/messages", "messages-panel"),
    ("/fax", "fax-panel"),
    ("/voicemail", "voicemail-panel"),
    ("/history", "history-panel"),
    ("/contacts", "contacts-panel"),
    ("/settings", "settings-panel"),
]


def journey_tab_navigation(driver, base: str, c: Check) -> None:
    driver.get(base + "/")
    wait(driver, lambda d: d.find_elements("css selector", "a.wp-nav-link"))
    driver.execute_script("window.__e2eMarker = 42;")
    for path, panel_id in TABS:
        link = wait(
            driver,
            lambda d, p=path: [
                el
                for el in d.find_elements("css selector", "a.wp-nav-link")
                if el.get_attribute("href").endswith(p)
            ],
        )[0]
        link.click()
        wait(driver, lambda d, pid=panel_id: d.find_elements("css selector", f"#{pid}"))
        wait(driver, lambda d, p=path: d.current_url.endswith(p))
        current = driver.execute_script(
            "return document.querySelector('a[aria-current=page]')?.getAttribute('href')"
        )
        c.ok(
            f"J2 {path} panel + aria-current + url",
            driver.current_url.endswith(path) and (current or "").endswith(path),
            f"url={driver.current_url} current={current}",
        )
    marker = driver.execute_script("return window.__e2eMarker")
    c.ok("J2 no reload across tabs", marker == 42, f"marker={marker}")


def _open_first_thread(driver, base: str) -> str:
    driver.get(base + "/messages")
    link = wait(
        driver,
        lambda d: d.find_elements("css selector", 'a[href^="/messages/"]'),
    )
    link = next(
        el
        for el in driver.find_elements("css selector", 'a[href^="/messages/"]')
        if "/messages/" in el.get_attribute("href")
    )
    href = link.get_attribute("href")
    link.click()
    wait(driver, lambda d: d.find_elements("css selector", "#thread-transcript"))
    return href


def journey_composer_send(driver, base: str, c: Check, body: str) -> None:
    _open_first_thread(driver, base)
    before = len(driver.find_elements("css selector", "#thread-transcript .wp-bubble"))
    area = wait(
        driver,
        lambda d: d.find_elements(
            "css selector", "form.wp-compose textarea[name=body]"
        ),
    )[0]
    area.send_keys(body)
    driver.find_element("css selector", "form.wp-compose button[type=submit]").click()
    try:
        wait(
            driver,
            lambda d: (
                len(d.find_elements("css selector", "#thread-transcript .wp-bubble"))
                > before
            ),
        )
        c.ok("J3 composer send lands the bubble", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J3 composer send lands the bubble", False, str(err)[:120])


def journey_live_inbound(driver, base: str, c: Check, sender: str, body: str) -> None:
    from selenium.common.exceptions import StaleElementReferenceException

    driver.get(base + "/messages")
    wait(driver, lambda d: d.find_elements("css selector", 'a[href^="/messages/"]'))
    driver.execute_script("window.__e2eMarker = 7;")
    seed = Seed(base)
    seed.hook_inbound(sender, body)

    def sender_row(d):
        try:
            return [
                el
                for el in d.find_elements("css selector", 'a[href^="/messages/"]')
                if sender in el.get_attribute("href") or sender in el.text
            ]
        except StaleElementReferenceException:
            return []  # the SSE morph swapped the rail mid-poll; the next poll re-finds

    try:
        wait(driver, sender_row)
        c.ok("J4 live inbound appears via SSE", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J4 live inbound appears via SSE", False, str(err)[:120])
    marker = driver.execute_script("return window.__e2eMarker")
    c.ok("J4 live inbound never reloaded", marker == 7, f"marker={marker}")


def journey_thread_pin(driver, base: str, c: Check) -> None:
    driver.get(base + "/messages")
    buttons = wait(
        driver,
        lambda d: d.find_elements("css selector", "button[hx-post*='/pin']"),
    )
    if not buttons:
        c.ok("J5 pin toggles the row state", False, "no pin button rendered")
        return
    buttons[0].click()
    try:
        wait(
            driver,
            lambda d: d.find_elements("css selector", ".wp-thread-row.wp-pinned"),
        )
        c.ok("J5 pin toggles the row state", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J5 pin toggles the row state", False, str(err)[:120])


def journey_snippet_fill(driver, base: str, c: Check, snippet: str) -> None:
    _open_first_thread(driver, base)
    chips = wait(
        driver,
        lambda d: d.find_elements("css selector", "button[data-snippet]"),
    )
    if not chips:
        c.ok("J6 snippet chip fills the composer", False, "no snippet chip rendered")
        return
    chips[0].click()
    value = driver.find_element(
        "css selector", "form.wp-compose textarea[name=body]"
    ).get_attribute("value")
    c.ok("J6 snippet chip fills the composer", value == snippet, f"value={value!r}")


def journey_contacts(driver, base: str, c: Check, name: str, number: str) -> None:
    from selenium.common.exceptions import StaleElementReferenceException

    def rows_named(d, want: bool):
        try:
            found = [
                el
                for el in d.find_elements("css selector", ".wp-thread-remote")
                if el.text == name
            ]
            return found if want else (not found)
        except StaleElementReferenceException:
            return [] if want else True  # mid-morph; the next poll re-finds

    driver.get(base + "/contacts")
    wait(driver, lambda d: d.find_elements("css selector", "#contacts-panel"))
    name_input = wait(
        driver,
        lambda d: d.find_elements(
            "css selector", "form input[name=name], form input[name='contact-name']"
        ),
    )[0]
    number_input = driver.find_element(
        "css selector", "form input[name=number], form input[name='contact-number']"
    )
    name_input.send_keys(name)
    number_input.send_keys(number)
    driver.find_element("css selector", "form button[type=submit]").click()
    try:
        wait(driver, lambda d: rows_named(d, True))
        c.ok("J7 contact add lands the row", True)
        delete = wait(
            driver,
            lambda d: d.find_elements(
                "css selector", "button[hx-post*='/contacts/delete']"
            ),
        )[0]
        delete.click()
        driver.switch_to.alert.accept()
        wait(driver, lambda d: rows_named(d, False))
        c.ok("J7 contact delete removes the row", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J7 contact add lands the row", False, str(err)[:120])


def journey_language_cookie(driver, base: str, c: Check) -> None:
    driver.get(base + "/")
    wait(driver, lambda d: d.find_elements("css selector", "a.wp-nav-link"))
    driver.add_cookie({"name": "wp-lang", "value": "de", "path": "/"})
    driver.refresh()
    try:
        wait(
            driver,
            lambda d: [
                el
                for el in d.find_elements("css selector", "a.wp-nav-link")
                if "Nachrichten" in el.text
            ],
        )
        c.ok("J8 wp-lang=de relabels the nav", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J8 wp-lang=de relabels the nav", False, str(err)[:120])


def journey_styled_404(driver, base: str, c: Check) -> None:
    driver.get(base + "/definitely/not/a/workflow/path")
    try:
        wait(driver, lambda d: d.find_elements("css selector", ".wp-notfound"))
        panel = driver.find_element("css selector", ".wp-notfound")
        c.ok(
            "J9 styled 404 with a way home",
            "/definitely/not/a/workflow/path" in panel.text
            and bool(panel.find_elements("css selector", "a.wp-notfound-back")),
            panel.text[:80],
        )
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J9 styled 404 with a way home", False, str(err)[:120])


def journey_palette(driver, base: str, c: Check) -> None:
    from selenium.webdriver.common.keys import Keys

    driver.get(base + "/")
    wait(driver, lambda d: d.find_elements("css selector", "a.wp-nav-link"))
    driver.find_element("css selector", "body").send_keys(Keys.CONTROL, "k")
    try:
        wait(driver, lambda d: d.find_elements("css selector", "#wp-palette"))
        c.ok("J10 Ctrl+K opens the palette", True)
        box = driver.find_element("css selector", "#wp-palette input")
        box.send_keys("fax")
        time.sleep(0.2)
        box.send_keys(Keys.ENTER)
        wait(
            driver,
            lambda d: (
                d.current_url.endswith("/fax")
                and d.find_elements("css selector", "#fax-panel")
            ),
        )
        c.ok("J10 palette enter navigates", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J10 Ctrl+K opens the palette", False, str(err)[:120])


# The island's generic class names (card, badge, button.primary ...) are
# scoped to .island: inside the island they resolve to the token surfaces,
# and the SAME class names inside the tab region carry none of that look.
# The scoping is pinned textually by TestIslandGenericSelectorsAreScoped;
# this probe pins it in a real browser's cascade.
ISLAND_SCOPE_PROBE = r"""
const root = document.querySelector("#tab-content");
const island = document.querySelector(".island");
if (!root || !island) { return {error: "no #tab-content or .island"}; }
const probe = (parent, cls) => {
  const el = document.createElement("div");
  el.className = cls;
  el.textContent = "probe";
  parent.appendChild(el);
  const cs = getComputedStyle(el);
  const out = {
    bg: cs.backgroundColor,
    color: cs.color,
    radius: cs.borderTopLeftRadius,
    borderWidth: cs.borderTopWidth,
  };
  el.remove();
  return out;
};
const reference = document.createElement("div");
reference.style.background = "var(--surface)";
document.body.appendChild(reference);
const surface = getComputedStyle(reference).backgroundColor;
reference.remove();
const dot = document.querySelector("#wp-sse-live");
const dotCs = dot ? getComputedStyle(dot) : null;
return {
  surface,
  sseDot: dot
    ? {
        position: dotCs.position,
        width: dotCs.width,
        radius: dotCs.borderTopLeftRadius,
        parent: dot.parentElement ? dot.parentElement.tagName : "",
        insideIsland: dot.closest(".island") !== null,
      }
    : null,
  islandCard: probe(island, "card"),
  tabCard: probe(root, "card"),
  islandBadge: probe(island, "badge"),
  tabBadge: probe(root, "badge"),
};
"""


def scope_verdict(probe: dict) -> tuple[bool, str]:
    """Pure decision over one ISLAND_SCOPE_PROBE result (self-tested)."""
    if "error" in probe:
        return False, probe["error"]
    card = probe["islandCard"]
    tab_card = probe["tabCard"]
    badge = probe["islandBadge"]
    tab_badge = probe["tabBadge"]
    transparent = "rgba(0, 0, 0, 0)"
    ok_card = card["bg"] == probe["surface"] and card["borderWidth"] != "0px"
    ok_tab_card = tab_card["bg"] == transparent and tab_card["borderWidth"] == "0px"
    ok_badge = badge["radius"] == "999px" and tab_badge["radius"] == "0px"
    detail = (
        f"surface={probe['surface']} islandCard={card} tabCard={tab_card} "
        f"islandBadge={badge} tabBadge={tab_badge}"
    )
    return ok_card and ok_tab_card and ok_badge, detail


def dot_verdict(probe: dict) -> tuple[bool, str]:
    """Pure decision over the live dot's half of one ISLAND_SCOPE_PROBE.

    The dot is appended to <body>, OUTSIDE .island, so a rule wrongly
    scoped under .island matches nothing and the dot flows inline: the
    2026-12-01 regression class, invisible to the textual pins."""
    dot = probe.get("sseDot")
    if not dot:
        return False, "no #wp-sse-live on the page"
    ok = (
        dot["position"] == "fixed"
        and dot["width"] != "auto"
        and dot["radius"] != "0px"
        and dot["parent"] == "BODY"
        and dot["insideIsland"] is False
    )
    return ok, f"sseDot={dot}"


def actions_verdict(measured: dict) -> tuple[bool, str]:
    """Pure decision over one ACTIONS_PROBE result (self-tested).

    Every action button of every voicemail row must sit inside its row's
    content box AND the viewport, in at most two lines, the page must not
    scroll sideways, and no caller label may be cut: the shared row grid
    once gave the actions a column narrower than one button and they left
    the panel at 390px (2026-12-08), and a wrap rule whose selector
    matched nothing truncated every long caller to an ellipsis on desktop
    (2026-12-18) while every byte-level pin stayed green."""
    rows = measured.get("rows") or []
    clipped = [row["id"] for row in rows if row["clipped"]]
    cut = [row["id"] for row in rows if row.get("callerClipped")]
    detail = f"vw={measured.get('vw')} docW={measured.get('docW')} rows=" + " ".join(
        f"{row['id']}:lines={row['lines']} callerClipped={row.get('callerClipped')}"
        for row in rows
    )
    ok = (
        bool(rows)
        and not clipped
        and not cut
        and max(row["lines"] for row in rows) <= 2
        and measured.get("docW", 1) <= measured.get("vw", 0)
    )
    return ok, detail


def playback_verdict(state: dict) -> tuple[bool, str]:
    """Pure decision over one NUDGE_PROBE state (self-tested).

    Two panel nudges land while a long clip plays, and the clip must run
    through both untouched: playback started on the element still in the
    DOM at the end, nothing emptied or reloaded it, its time never
    stepped back, it was never paused before its own end, and it reached
    that end. A morph that writes the recording URL back onto `src`
    restarts the clip (the 2026-12-10 production defect), which shows up
    as a second load and a jump back toward zero."""
    counts = {
        key: int(state.get(key) or 0)
        for key in (
            "played",
            "ended",
            "pauses",
            "jumps",
            "error",
            "emptied",
            "loads",
            "swaps",
        )
    }
    samples = state.get("samples") or []
    ok = (
        counts["played"] >= 1
        and counts["ended"] >= 1
        and not counts["pauses"]
        and not counts["jumps"]
        and not counts["error"]
        and not counts["emptied"]
        and counts["loads"] <= 1
        and counts["swaps"] >= 2
        and state.get("same") is True
        and all(sample.get("same") for sample in samples)
    )
    detail = " ".join(f"{key}={value}" for key, value in counts.items())
    detail += f" same={state.get('same')} last={state.get('last')} samples=["
    detail += " ".join(
        f"{sample.get('why')}:{sample.get('t')}/{'paused' if sample.get('paused') else 'running'}"
        for sample in samples
    )
    return ok, detail + "]"


def journey_island_scope(driver, base: str, c: Check) -> None:
    driver.get(base + "/")
    try:
        wait(driver, lambda d: d.find_elements("css selector", ".island .card"))
        wait(driver, lambda d: d.find_elements("css selector", "#tab-content"))
        wait(
            driver,
            lambda d: d.find_elements("css selector", "#wp-sse-live"),
            timeout=15,
        )
        probe = driver.execute_script(ISLAND_SCOPE_PROBE)
        ok, detail = scope_verdict(probe)
        c.ok("J11 island generic classes stay scoped to .island", ok, detail)
        ok, detail = dot_verdict(probe)
        c.ok("J12 live dot is styled though it sits outside .island", ok, detail)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J11 island generic classes stay scoped to .island", False, str(err)[:120])
        c.ok(
            "J12 live dot is styled though it sits outside .island",
            False,
            str(err)[:120],
        )


def wav_silence(seconds: float = 0.6, rate: int = 8000) -> bytes:
    """A minimal valid WAV (PCM16 mono) of silence — enough for
    Chromium to keep an <audio> element playing."""
    import struct

    frames = int(rate * seconds)
    data = b"\x00\x00" * frames
    header = struct.pack(
        "<4sI4s4sIHHIIHH4sI",
        b"RIFF",
        36 + len(data),
        b"WAVE",
        b"fmt ",
        16,
        1,
        1,
        rate,
        rate * 2,
        2,
        16,
        b"data",
        len(data),
    )
    return header + data


# mod_voicemail's messages table, read from the pinned FreeSWITCH 1.11.1
# source (mod_voicemail.c): the native phone API reads it read-only, and
# the stand-in applies a write before it answers +OK, as mod_voicemail
# does.
VOICEMAIL_SCHEMA = """create table voicemail_msgs (
    created_epoch INTEGER,
    read_epoch INTEGER,
    username VARCHAR(255),
    domain VARCHAR(255),
    uuid VARCHAR(255),
    cid_name VARCHAR(255),
    cid_number VARCHAR(255),
    in_folder VARCHAR(255),
    file_path VARCHAR(255),
    message_len INTEGER,
    flags VARCHAR(255),
    read_flags VARCHAR(255),
    forwarded_by VARCHAR(255)
)"""
VOICEMAIL_INSERT = (
    "insert into voicemail_msgs (created_epoch, read_epoch, username, domain,"
    " uuid, cid_name, cid_number, in_folder, file_path, message_len, flags,"
    " read_flags, forwarded_by) values (?, ?, ?, ?, ?, ?, ?, 'inbox', ?, ?, '', '', '')"
)


def esl_reply(text: str) -> bytes:
    """A command/reply frame: the framing `auth` answers in (captured)."""
    return f"Content-Type: command/reply\nReply-Text: {text}\n\n".encode()


def esl_api(body: str) -> bytes:
    """An api/response frame: the framing every `api` command answers in
    (captured), the verdict riding the body and Content-Length counting
    its bytes."""
    return f"Content-Type: api/response\nContent-Length: {len(body.encode())}\n\n{body}".encode()


class FakePBX:
    """The loopback stand-in for FreeSWITCH's own state: the three sources
    the native phone API reads (event socket, voicemail database, CDR
    file). The socket speaks the captured wire (the telephony stack's
    tests/fixtures/esl-*.json, FreeSWITCH 1.11.1): the auth/request
    greeting, command/reply frames for `auth`, api/response frames for
    the `api` commands, and a voicemail write applied to the mailbox
    BEFORE +OK, as mod_voicemail does. The mailbox holds one live
    recording (a WAV where FreeSWITCH keeps it) and one dead one (no
    file: the honest-toast-once contract); the CDR file is empty. The
    webphone server directory-verifies logins over the socket
    (`user_data <ext>@<domain> param password`), so `password` must be
    the extensions' SIP password and this must be up before boot."""

    DOMAIN = "pbx.test"
    # FreeSWITCH's own root: the database stores recording paths under
    # it, the stand-in keeps the files under `root`, and the server is
    # told to translate one into the other (phone_api.fs_root).
    FS_ROOT = "/var/lib/freeswitch"
    # The extensions the stand-in knows a directory password for; each
    # one gets the same two messages.
    EXTENSIONS = ("1001", "1002")
    # mod_voicemail's answer to a command naming no profile (read from
    # mod_voicemail.c 1.11.1, never captured): a green run never hears it.
    NO_PROFILE = "-ERR can't find user or profile.\n"
    # A command FreeSWITCH does not know (captured, `api nonsense_command`).
    NOT_FOUND = "-ERR {verb} Command not found!\n"

    _directory = re.compile(r"([0-9]+)@(\S+) param password")
    _read = re.compile(r"([0-9]+)@(\S+) (read|unread) ([A-Za-z0-9_-]+)")
    _delete = re.compile(r"([0-9]+)@(\S+) ([A-Za-z0-9_-]+)")

    def __init__(self, root: str, password: str, esl_password: str) -> None:
        self.root = root
        self.password = password
        self.esl_password = esl_password
        # The mailbox messages() and read_state() answer: the session's
        # active line, which a journey names through watch().
        self.extension = self.EXTENSIONS[0]
        os.makedirs(root, exist_ok=True)
        self.esl_password_file = f"{root}/esl-password"
        with open(self.esl_password_file, "w", encoding="utf-8") as handle:
            handle.write(esl_password)  # nosec B105 - fixture secret for the self-booted test server
        self.db_path = f"{root}/voicemail_default.db"
        self.cdr_path = f"{root}/Master.csv"
        with open(self.cdr_path, "w", encoding="utf-8") as handle:
            handle.write("")  # an empty call history
        now = int(time.time())
        rows = []
        for extension in self.EXTENSIONS:
            for uuid, seconds, created, read, recorded in (
                ("e2e-live-uuid", 3, now, False, True),
                ("e2e-dead-uuid", 4, now - 60, True, False),
            ):
                stored = self.stored_path(extension, uuid)
                rows.append(
                    (
                        created,
                        created + 60 if read else 0,
                        extension,
                        uuid,
                        seconds,
                        stored,
                    )
                )
                if recorded:
                    self._write(stored, wav_silence())
        db = sqlite3.connect(self.db_path)
        try:
            db.execute(VOICEMAIL_SCHEMA)
            db.executemany(
                VOICEMAIL_INSERT,
                [
                    (
                        created,
                        read_epoch,
                        extension,
                        self.DOMAIN,
                        uuid,
                        # A CID name long enough to overflow the desktop
                        # text column: the caller wraps instead of
                        # truncating, and the actions probe measures that
                        # the label is not cut.
                        "Live Recording With An Extremely Long Caller Identification Name"
                        if uuid == "e2e-live-uuid"
                        else "Dead Recording",
                        "+441632960901" if uuid == "e2e-live-uuid" else "+441632960902",
                        stored,
                        seconds,
                    )
                    for created, read_epoch, extension, uuid, seconds, stored in rows
                ],
            )
            db.commit()
        finally:
            db.close()

        outer = self

        class Handler(socketserver.BaseRequestHandler):
            """One event-socket connection: greet, then answer each
            command that ends with a blank line."""

            def handle(self) -> None:
                self.request.sendall(b"Content-Type: auth/request\n\n")
                pending = b""
                while True:
                    try:
                        chunk = self.request.recv(4096)
                    except OSError:
                        return
                    if not chunk:
                        return
                    pending += chunk
                    while b"\n\n" in pending:
                        raw, pending = pending.split(b"\n\n", 1)
                        self.request.sendall(
                            outer.answer(raw.decode("utf-8", "replace").strip())
                        )

        class Server(socketserver.ThreadingTCPServer):
            allow_reuse_address = True
            daemon_threads = True

        self._server = Server(("127.0.0.1", 0), Handler)
        self.port = self._server.server_address[1]
        self._thread = threading.Thread(target=self._server.serve_forever, daemon=True)

    def stored_path(self, extension: str, uuid: str) -> str:
        """FreeSWITCH's own path of one recording."""
        return f"{self.FS_ROOT}/storage/voicemail/default/{self.DOMAIN}/{extension}/{uuid}.wav"

    def _write(self, stored: str, content: bytes) -> None:
        """Put a recording where the server resolves FreeSWITCH's path."""
        path = self.root + stored.removeprefix(self.FS_ROOT)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as handle:
            handle.write(content)

    def answer(self, command: str) -> bytes:
        """The frame one command gets, in the captured framings."""
        if command.startswith("auth "):
            if command == "auth " + self.esl_password:
                return esl_reply("+OK accepted")
            return esl_reply("-ERR command not found")
        if not command.startswith("api "):
            return esl_reply("-ERR command not found")
        verb, _, rest = command[4:].partition(" ")
        if match := self._directory.fullmatch(rest):
            if match[1] in self.EXTENSIONS:
                return esl_api(self.password)
            return esl_api(self.NO_PROFILE)
        if match := self._read.fullmatch(rest):
            if self._apply(match[1], match[4], read=match[3] == "read"):
                return esl_api("+OK\n")
            return esl_api(self.NO_PROFILE)
        if match := self._delete.fullmatch(rest):
            if self._apply(match[1], match[3], delete=True):
                return esl_api("+OK\n")
            return esl_api(self.NO_PROFILE)
        return esl_api(self.NOT_FOUND.format(verb=verb))

    def _apply(
        self, extension: str, uuid: str, *, read: bool = False, delete: bool = False
    ) -> bool:
        """Do what mod_voicemail does before it answers +OK; False when
        the command named no message."""
        db = sqlite3.connect(self.db_path, timeout=5)
        try:
            with db:
                if delete:
                    cursor = db.execute(
                        "delete from voicemail_msgs where username = ? and uuid = ?",
                        (extension, uuid),
                    )
                else:
                    cursor = db.execute(
                        "update voicemail_msgs set read_epoch = ? where username = ? and uuid = ?",
                        (int(time.time()) if read else 0, extension, uuid),
                    )
            return cursor.rowcount > 0
        finally:
            db.close()

    def watch(self, extension: str) -> None:
        """Name the line whose mailbox the journeys read as the PBX's
        truth (the session's active line)."""
        self.extension = extension

    def add_message(
        self,
        uuid: str,
        cid_number: str,
        cid_name: str,
        seconds: int,
        created: int,
        *,
        read: bool,
    ) -> None:
        """Seed the watched line's mailbox with one more message, its
        recording where FreeSWITCH keeps it."""
        stored = self.stored_path(self.extension, uuid)
        self._write(stored, wav_silence(float(seconds)))
        db = sqlite3.connect(self.db_path, timeout=5)
        try:
            with db:
                db.execute(
                    VOICEMAIL_INSERT,
                    (
                        created,
                        created + 60 if read else 0,
                        self.extension,
                        self.DOMAIN,
                        uuid,
                        cid_name,
                        cid_number,
                        stored,
                        seconds,
                    ),
                )
        finally:
            db.close()

    def drop_message(self, uuid: str) -> None:
        """Forget one message of the watched line, whatever the product did."""
        self._apply(self.extension, uuid, delete=True)

    @property
    def messages(self) -> list[dict]:
        """The watched line's mailbox rows as the PBX holds them."""
        db = sqlite3.connect(self.db_path, timeout=5)
        try:
            return [
                {"uuid": uuid, "read": read_epoch > 0}
                for uuid, read_epoch in db.execute(
                    "select uuid, read_epoch from voicemail_msgs"
                    " where username = ? order by created_epoch desc",
                    (self.extension,),
                )
            ]
        finally:
            db.close()

    def read_state(self, uuid: str) -> bool | None:
        """The PBX's truth for one message, or None once it is deleted."""
        held = [m["read"] for m in self.messages if m["uuid"] == uuid]
        return held[0] if held else None

    def env(self) -> dict:
        """The phone_api block for the server's environment."""
        return {
            "WEBPHONE_PHONE_API__ESL_PORT": str(self.port),
            "WEBPHONE_PHONE_API__ESL_PASSWORD_FILE": self.esl_password_file,
            "WEBPHONE_PHONE_API__DOMAIN": self.DOMAIN,
            "WEBPHONE_PHONE_API__VOICEMAIL_DB": self.db_path,
            "WEBPHONE_PHONE_API__CDR_FILE": self.cdr_path,
            "WEBPHONE_PHONE_API__FS_ROOT": self.root,
        }

    def start(self) -> FakePBX:
        self._thread.start()
        return self

    def stop(self) -> None:
        self._server.shutdown()
        self._server.server_close()


def _first_thread_id(driver, base: str) -> str:
    driver.get(base + "/messages")
    link = wait(
        driver,
        lambda d: d.find_elements("css selector", 'a[href^="/messages/"]'),
    )[0]
    return link.get_attribute("href").rstrip("/").rsplit("/", 1)[-1]


def mint_enroll_token(
    binary: str, config_path: str, datadir: str, addr: str, email: str
) -> str:
    """Mint a one-time enrollment token with the `-enroll-passkey` CLI
    one-shot, under the SAME config file + data dir the booted server
    holds (the shared-journal contract). Retried once: both processes
    open the SQLite journal, and a busy lock is a race, not a verdict."""
    os.makedirs(
        datadir, exist_ok=True
    )  # SQLite cannot open the enroll journal in a missing parent dir
    env = dict(os.environ)
    env.update(
        {
            "WEBPHONE_CONFIG": config_path,
            "WEBPHONE_DATA_DIR": datadir,
            "WEBPHONE_ADDR": addr,
            "WEBPHONE_GATEWAY__WEBHOOK_SECRET": "test-secret",  # nosec B105 - fixture secret, same shape the server booted with
        }
    )
    done = None
    for _ in (1, 2):
        done = subprocess.run(  # nosec B603 - argv-list (no shell) run of the CLI one-shot under test
            [binary, "-enroll-passkey", email],
            env=env,
            capture_output=True,
            text=True,
            check=False,
        )
        match = re.search(r"token=([A-Za-z0-9_-]+)", done.stdout)
        if match:
            return match.group(1)
        time.sleep(1)
    if done is None:
        raise RuntimeError("enroll token mint never ran")
    raise RuntimeError(
        f"enroll token mint failed: rc={done.returncode} err={(done.stderr or '')[:160]}"
    )


def journey_passkey(driver, domain_base: str, c: Check, token: str, email: str) -> None:
    """The full passkey lane on the DOMAIN origin: CLI-minted token →
    the /enroll ceremony → the /login ceremony → a MAPPED session
    (LoginEmail set) — the substrate the admin + switcher journeys
    need, driven through chromedriver's virtual authenticator."""
    from selenium.webdriver.common.virtual_authenticator import (
        VirtualAuthenticatorOptions,
    )

    opts = VirtualAuthenticatorOptions()
    opts.protocol = VirtualAuthenticatorOptions.Protocol.CTAP2
    opts.transport = VirtualAuthenticatorOptions.Transport.INTERNAL
    opts.has_resident_key = True
    opts.is_user_verified = True
    driver.add_virtual_authenticator(opts)

    driver.get(domain_base + "/enroll?token=" + token)

    # The module prefills the token input at load — its presence with the
    # value is the proof the submit handler is bound (never click before).
    def token_prefilled(d: object) -> bool:
        els = d.find_elements("css selector", "#enroll-token")  # type: ignore[attr-defined]
        return bool(els) and els[0].get_attribute("value") == token

    wait(driver, token_prefilled, timeout=15)
    try:
        driver.find_element("css selector", "#enroll-credential-name").send_keys("e2e")
        driver.find_element("css selector", "#enroll-form button[type=submit]").click()
        wait(
            driver,
            lambda d: d.find_elements("css selector", "#enroll-form[hidden]"),
            timeout=20,
        )
        c.ok("J-passkey enroll ceremony completes", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        error = driver.find_elements("css selector", "#enroll-error:not([hidden])")
        detail = error[0].text[:80] if error else ""
        c.ok(
            "J-passkey enroll ceremony completes",
            False,
            f"{str(err)[:100]} {detail}".strip(),
        )

    driver.get(domain_base + "/login")
    wait(driver, lambda d: d.find_elements("css selector", "#lp-login-form"))
    try:
        driver.find_element("css selector", "#lp-email").send_keys(email)
        driver.find_element("css selector", "#lp-login-btn").click()
        wait(
            driver,
            lambda d: (
                d.current_url.rstrip("/") == domain_base
                and bool(d.find_elements("css selector", "#reg-status"))
            ),
            timeout=20,
        )
        c.ok("J-passkey login lands on the shell", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        error = driver.find_elements("css selector", "#lp-error:not([hidden])")
        detail = error[0].text[:80] if error else ""
        c.ok(
            "J-passkey login lands on the shell",
            False,
            f"{str(err)[:100]} {detail}".strip(),
        )
    try:
        who = driver.find_element("css selector", "#whoami-ext").text
        c.ok(
            "J-passkey whoami names the mapped user on the first line",
            "Ops User" in who and "+49 30 1110001" in who,
            f"whoami={who[:80]}",
        )
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-passkey whoami names the mapped user", False, str(err)[:120])


def journey_admin(driver, base: str, c: Check, thread_id: str) -> None:
    driver.get(base + "/")
    wait(driver, lambda d: d.find_elements("css selector", "a.wp-nav-link"))
    admin_links = [
        el
        for el in driver.find_elements("css selector", "a.wp-nav-link")
        if el.get_attribute("href").endswith("/admin")
    ]
    c.ok("J-admin nav link renders for the mapped admin", bool(admin_links))
    if not admin_links:
        return
    admin_links[0].click()
    wait(driver, lambda d: d.find_elements("css selector", "#admin-panel"))
    c.ok("J-admin /admin panel renders", True)
    c.ok(
        "J-admin thread inventory lists the seeded thread",
        bool(driver.find_elements("css selector", "a.wp-admin-thread-row")),
    )
    driver.get(base + f"/admin/threads/{thread_id}")
    wait(driver, lambda d: d.find_elements("css selector", "#admin-thread"))
    c.ok("J-admin thread deep link renders", True)


def journey_line_switcher(driver, base: str, c: Check) -> None:
    """The DESIGNED success path: a mapped multi-line session switches
    to its second owned line. The island POSTs /api/session/switch and
    RELOADS through the one boot path; the re-rendered switcher + whoami
    carry the new active line (the extension-login 403-deny shape is a
    different session class this harness no longer drives here)."""
    driver.get(base + "/")
    select = wait(
        driver, lambda d: d.find_elements("css selector", "#wp-ext-switch"), timeout=15
    )[0]
    options = select.find_elements("css selector", "option")
    labels = [opt.text.strip() for opt in options]
    c.ok(
        "J-switch renders one option per owned line, labelled by number only",
        len(options) == 2 and all(label.startswith("+") for label in labels),
        f"labels={labels}",
    )
    current = select.get_attribute("value")
    c.ok(
        "J-switch active line is the first owned line",
        current == "1001",
        f"value={current}",
    )
    if current != "1001":
        return
    try:
        from selenium.webdriver.support.select import Select

        Select(select).select_by_value("1002")

        def switched(d):
            try:
                els = d.find_elements("css selector", "#wp-ext-switch")
                return bool(els) and els[0].get_attribute("value") == "1002"
            except Exception:  # noqa: BLE001 - mid-reload staleness, the next poll re-finds
                return False

        wait(driver, switched, timeout=25)

        def landed(d):
            try:
                els = d.find_elements("css selector", "#whoami-ext")
                return bool(els) and "+49 30 1110002" in els[0].text
            except Exception:  # noqa: BLE001 - mid-reload staleness, the next poll re-finds
                return False

        # The select keeps the user's optimistic choice until the reload
        # re-renders it, so `switched` can pass pre-reload (the CI red of
        # 2026-12-11 read the OLD whoami off the un-reloaded page): the
        # whoami text is the landed-state check, so poll it, never read
        # it once.
        wait(driver, landed, timeout=25)
        who = driver.find_element("css selector", "#whoami-ext").text
        c.ok(
            "J-switch reload lands with whoami on the second line",
            True,
            f"whoami={who[:80]}",
        )
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-switch reload lands with whoami on the second line",
            False,
            str(err)[:120],
        )
    try:
        wait(
            driver,
            lambda d: d.find_elements("css selector", "#wp-sse-live"),
            timeout=15,
        )
        c.ok("J-switch SSE resubscribes after the reload", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-switch SSE resubscribes after the reload", False, str(err)[:120])


def journey_dial_gate(driver, base: str, c: Check, seed: Seed, remote: str) -> None:
    def gate(extension_override: bool) -> tuple[int, bytes]:
        body = json.dumps({"remote": remote, "override": extension_override}).encode()
        return seed.request("POST", "/api/dials", body, "application/json")

    status, first = gate(False)
    _, second = gate(False)
    override_status, third = gate(True)
    first_verdict = json.loads(first)
    second_verdict = json.loads(second)
    third_verdict = json.loads(third)
    c.ok(
        "J-dial gate records, denies, then the override re-allows",
        status == 200
        and override_status == 200
        and first_verdict.get("allowed") is True
        and second_verdict.get("allowed") is False
        and third_verdict.get("allowed") is True,
        f"first={first_verdict} second={second_verdict} third={third_verdict}",
    )

    driver.get(base + "/")
    wait(driver, lambda d: d.find_elements("css selector", "#dial-form"))
    # dest.clear()/send_keys trips chromedriver interactability on this
    # island form; set the value + submit through the DOM instead — the
    # island's own listeners fire either way.
    driver.execute_script(
        "document.getElementById('dest').value = arguments[0];"
        "document.getElementById('dial-form').requestSubmit();",
        remote,
    )
    try:
        chip = wait(
            driver,
            lambda d: d.find_elements("css selector", "#wp-dial-cooldown"),
            timeout=15,
        )[0]
        buttons = chip.find_elements("css selector", "button")
        c.ok(
            "J-dial denied dial renders the inline state + Dial anyway chip",
            bool(buttons),
            f"chip-buttons={len(buttons)}",
        )
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-dial denied dial renders the inline state chip", False, str(err)[:120])


def journey_voicemail(
    driver, base: str, c: Check, fake: FakePBX, shots: str | None = None
) -> None:
    from selenium.common.exceptions import StaleElementReferenceException

    # The boot-time voicemail re-fetch morphs the panel shortly after
    # load: re-find + click with a stale-retry instead of holding a
    # reference across the swap.
    def click_retry(selector: str) -> None:
        for _ in range(8):
            try:
                driver.find_element("css selector", selector).click()
                return
            except StaleElementReferenceException:
                time.sleep(0.4)
        driver.find_element("css selector", selector).click()

    # The owner's eyes are the UI bar: the shots ride the same settled
    # states the checks just proved and must never fail the journey.
    shots_dir = shots or ""
    if shots_dir:
        try:
            os.makedirs(shots_dir, exist_ok=True)
        except Exception as err:  # noqa: BLE001 - shots are best effort
            print(f"  [shot] {shots_dir} not usable: {str(err)[:120]}")
            shots_dir = ""

    def shot(name: str) -> None:
        if not shots_dir:
            return
        try:
            path = os.path.join(shots_dir, name)
            driver.get_screenshot_as_file(path)
            print(f"  [shot] {path}")
        except Exception as err:  # noqa: BLE001 - shots are best effort
            print(f"  [shot] {name} failed: {str(err)[:120]}")

    # One row's read truth as the DOM holds it, sampled in a single script
    # call so a morph can never tear the answers apart. The toggle names
    # the state it will SET: "read=0" on its hx-post means the row is
    # currently read.
    row_probe = """
        var args = arguments[0];
        var row = document.getElementById('vm-' + args.uuid);
        if (!row) return {gone: true};
        var chip = row.querySelector('.wp-muted .inline-flex');
        var toggle = document.getElementById('vm-read-' + args.uuid);
        var post = toggle ? (toggle.getAttribute('hx-post') || '') : '';
        return {
            gone: false,
            unread: row.classList.contains('wp-unread'),
            chip: !!chip,
            toggleSetsRead: post.indexOf('read=1') !== -1,
            toggleSetsUnread: post.indexOf('read=0') !== -1,
        };
    """

    def row_read(uuid: str) -> dict:
        return driver.execute_script(row_probe, {"uuid": uuid}) or {}

    def read_all_buttons(d) -> list:
        return d.find_elements("css selector", "#voicemail-panel .wp-vm-read-all")

    def pbx_states() -> dict:
        return {m["uuid"]: m["read"] for m in fake.messages}

    # The row's DOM verdict for one read state. The toggle names the state
    # it will SET, the inverse of the row's current one: an unread row's
    # toggle posts read=1, a read row's posts read=0.
    def dom_shows(uuid: str, read: bool, read_all: bool) -> bool:
        dom = row_read(uuid)
        return (
            not dom.get("gone")
            and dom.get("unread") is (not read)
            and dom.get("chip") is (not read)
            and dom.get("toggleSetsUnread" if read else "toggleSetsRead") is True
            and bool(read_all_buttons(driver)) is read_all
        )

    # The user's truth is BOTH sides agreeing: the PBX holds the state and
    # the panel has re-rendered it after the morph. Waiting for the pair
    # keeps a mid-swap snapshot from satisfying either half alone.
    def settled(uuid: str, *, read: bool, read_all: bool):
        return lambda d: (
            fake.read_state(uuid) is read and dom_shows(uuid, read, read_all)
        )

    driver.get(base + "/voicemail")
    # The PBX's truth is the ACTIVE line's mailbox: earlier journeys
    # switched lines, and every line has its own.
    switch = wait(driver, lambda d: d.find_elements("css selector", "#wp-ext-switch"))
    fake.watch(switch[0].get_attribute("value"))
    try:
        rows = wait(driver, lambda d: d.find_elements("css selector", "[data-vm-play]"))
        c.ok("J-vm rows render from the phone API", len(rows) == 2, f"rows={len(rows)}")
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-vm rows render from the phone API", False, str(err)[:120])
        return

    try:
        # Before any click: the live row is unread (the PBX says so, the
        # row class says so, the chip says so) and the bulk action exists
        # because an unread row does. The dead row starts read: no chip,
        # no unread class, its toggle offers to mark read.
        wait(
            driver,
            lambda d: (
                pbx_states() == {"e2e-live-uuid": False, "e2e-dead-uuid": True}
                and dom_shows("e2e-live-uuid", read=False, read_all=True)
                and dom_shows("e2e-dead-uuid", read=True, read_all=True)
            ),
            timeout=15,
        )
        c.ok("J-vm unread row carries the New chip and offers Mark all read", True)
        shot("voicemail-desktop-unread.png")
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-vm unread row carries the New chip and offers Mark all read",
            False,
            f"{str(err)[:120]} pbx={pbx_states()} dom={row_read('e2e-live-uuid')}",
        )

    # The phone is a first-class surface, and the shared row grid once gave
    # the actions a column narrower than one button: they left the panel at
    # 390px (2026-12-08) while every byte-level pin stayed green. At the
    # journey's own width and at two phone widths every action must sit
    # inside its row and the viewport, in at most two lines, and no caller
    # label may be cut (a wrap rule whose selector matched nothing,
    # 2026-12-18). Measured, never shot; the mobile shot rides the same
    # resize.
    ACTIONS_PROBE = """
        var vw = document.documentElement.clientWidth;
        var out = {vw: vw, docW: document.documentElement.scrollWidth, rows: []};
        Array.prototype.slice.call(document.querySelectorAll('#voicemail-panel .wp-vm-row'))
            .forEach(function (row) {
                var cs = getComputedStyle(row);
                var b = row.getBoundingClientRect();
                var left = b.left + parseFloat(cs.paddingLeft) + parseFloat(cs.borderLeftWidth);
                var right = b.right - parseFloat(cs.paddingRight) - parseFloat(cs.borderRightWidth);
                var clipped = 0;
                var tops = [];
                Array.prototype.slice.call(row.querySelectorAll('.wp-row-actions button'))
                    .forEach(function (btn) {
                        var r = btn.getBoundingClientRect();
                        if (r.right > right + 0.5 || r.left < left - 0.5
                            || r.right > vw + 0.5 || r.left < -0.5) clipped += 1;
                        // Flex centering can park a shorter button a few px
                        // below its line neighbours (the 2026-12-09
                        // 44px-danger-pill class): a new line starts only
                        // past the row gap, never at any top change.
                        var t = Math.round(r.top);
                        if (!tops.some(function (seen) { return Math.abs(seen - t) <= 8; })) {
                            tops.push(t);
                        }
                    });
                // The caller wraps instead of truncating: the number's
                // tail is the callback. A Range over the label reports
                // every glyph box, clipped ones included, so a box that
                // runs past the label's own box is a cut caller.
                var caller = row.querySelector('.wp-thread-remote');
                var callerClipped = false;
                if (caller) {
                    var cb = caller.getBoundingClientRect();
                    var range = document.createRange();
                    range.selectNodeContents(caller);
                    callerClipped = Array.prototype.some.call(
                        range.getClientRects(),
                        function (r) {
                            return r.width > 0 && (r.right > cb.right + 1 || r.left < cb.left - 1);
                        }
                    );
                }
                out.rows.push({
                    id: row.id, clipped: clipped, lines: tops.length, callerClipped: callerClipped
                });
            });
        return out;
    """
    for width, height, name in (
        (0, 0, "desktop"),
        (390, 844, "mobile"),
        (360, 740, "narrow"),
    ):
        label = f"J-vm actions stay inside the panel at {name} width"
        previous = driver.get_window_size()
        try:
            if width:
                driver.set_window_size(width, height)
            time.sleep(0.6)
            ok, detail = actions_verdict(driver.execute_script(ACTIONS_PROBE) or {})
            c.ok(label, ok, detail)
            if name == "mobile":
                shot("voicemail-mobile-unread.png")
        except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
            c.ok(label, False, str(err)[:120])
        finally:
            if width:
                driver.set_window_size(previous["width"], previous["height"])
    time.sleep(0.4)

    # The live-recording check below covers the FIRST morph of a play (the
    # read receipt lands about 20 ms after `playing`). The production
    # defect was every morph: the phone API signs a fresh recording URL on
    # each message-list read, and a panel swap that synced it onto `src`
    # re-ran the media load and silenced the clip. A long clip plays at 4x
    # while two more nudges land inside it; the clip must run through both.
    NUDGE_PROBE_INSTALL = """
        var uuid = arguments[0];
        var id = 'vm-audio-' + uuid;
        var el = document.getElementById(id);
        if (!el) return false;
        if (window.__vmNudgeProbe) {
            clearInterval(window.__vmNudgeProbe.timer);
            document.removeEventListener('htmx:afterSwap', window.__vmNudgeProbe.onSwap);
        }
        var probe = window.__vmNudgeProbe = {
            orig: el, samples: [], swaps: 0, pauses: 0, jumps: 0, maxTime: 0,
            played: 0, ended: 0, error: 0, emptied: 0, loads: 0,
        };
        var audio = function () { return document.getElementById(id); };
        var stamp = function (why) {
            var a = audio();
            probe.samples.push({
                why: why,
                t: a ? Math.round(a.currentTime * 100) / 100 : -1,
                paused: a ? a.paused : null,
                same: a === probe.orig,
            });
        };
        el.addEventListener('play', function () { el.playbackRate = 4; });
        el.addEventListener('playing', function () { probe.played += 1; });
        el.addEventListener('pause', function () { if (!el.ended) probe.pauses += 1; });
        el.addEventListener('ended', function () { probe.ended += 1; stamp('ended'); });
        el.addEventListener('error', function () { probe.error += 1; });
        el.addEventListener('emptied', function () { probe.emptied += 1; });
        el.addEventListener('loadstart', function () { probe.loads += 1; });
        probe.onSwap = function (e) {
            var target = e.detail && e.detail.target;
            if (!target || target.id !== 'tab-content') return;
            probe.swaps += 1;
            stamp('swap');
        };
        document.addEventListener('htmx:afterSwap', probe.onSwap);
        probe.timer = setInterval(function () {
            var a = audio();
            if (!a) return;
            if (a.currentTime + 0.05 < probe.maxTime) probe.jumps += 1;
            probe.maxTime = Math.max(probe.maxTime, a.currentTime);
        }, 250);
        return true;
    """
    NUDGE_PROBE_PLAYING = """
        var p = window.__vmNudgeProbe;
        return !!(p && p.played);
    """
    NUDGE_PROBE_STATE = """
        var p = window.__vmNudgeProbe;
        if (!p) return null;
        var a = document.getElementById('vm-audio-' + arguments[0]);
        return {
            played: p.played, ended: p.ended, pauses: p.pauses, jumps: p.jumps,
            error: p.error, emptied: p.emptied, loads: p.loads, swaps: p.swaps,
            same: a === p.orig,
            last: a ? Math.round(a.currentTime * 100) / 100 : -1,
            samples: p.samples,
        };
    """
    NUDGE_PROBE_STOP = """
        var p = window.__vmNudgeProbe;
        if (!p) return;
        clearInterval(p.timer);
        document.removeEventListener('htmx:afterSwap', p.onSwap);
    """
    nudge_uuid = "e2e-long-uuid"
    nudge_label = "J-vm panel nudges mid-playback leave the clip playing"

    def nudge_panel() -> None:
        driver.execute_script(
            "window.htmx.trigger('#voicemail-panel', 'sse:voicemail');"
        )

    def nudge_state() -> dict:
        try:
            return driver.execute_script(NUDGE_PROBE_STATE, nudge_uuid) or {}
        except Exception:  # noqa: BLE001 - a dead page reports as no state
            return {}

    def confirm_dialogs() -> None:
        driver.execute_script("window.confirm = function () { return true; };")

    confirm_dialogs()
    # The recording sits where FreeSWITCH keeps it and the native phone
    # API serves it from there; sixty seconds of silence at 8x play for
    # about seven, long enough for two panel nudges on a loaded host.
    fake.add_message(
        nudge_uuid, "+441632960903", "Long Recording", 60, int(time.time()), read=True
    )
    step = "render the long row"
    try:
        nudge_panel()
        wait(
            driver,
            lambda d: d.find_elements("css selector", f"[data-vm-play='{nudge_uuid}']"),
            timeout=15,
        )
        step = "install the probe"
        driver.execute_script(NUDGE_PROBE_INSTALL, nudge_uuid)
        step = "start playback"
        click_retry(f"[data-vm-play='{nudge_uuid}']")
        wait(driver, lambda d: d.execute_script(NUDGE_PROBE_PLAYING), timeout=15)
        step = "play through two nudges"
        for _ in range(2):
            time.sleep(1.5)
            nudge_panel()
        wait(driver, lambda d: nudge_state().get("ended"), timeout=45)
        ok, detail = playback_verdict(nudge_state())
        c.ok(nudge_label, ok, detail)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        reason = str(err)[:80] or type(err).__name__
        c.ok(nudge_label, False, f"at '{step}': {reason} {nudge_state()}")
    finally:
        # The row leaves through the product's own delete lane and the
        # fake forgets it whatever happened above, so the checks that
        # follow see exactly the two rows they were written against.
        try:
            driver.execute_script(NUDGE_PROBE_STOP)
        except Exception:  # noqa: BLE001, S110 - a dead page has no probe to stop
            pass
        try:
            confirm_dialogs()
            click_retry(
                f"button[hx-post^='/voicemail/delete'][hx-post*='uuid={nudge_uuid}']"
            )
            wait(
                driver,
                lambda d: (
                    not d.find_elements(
                        "css selector", f"[data-vm-play='{nudge_uuid}']"
                    )
                ),
                timeout=15,
            )
        except Exception:  # noqa: BLE001, S110 - cleanup is best effort, the resync below owns it
            pass
        fake.drop_message(nudge_uuid)
        nudge_panel()
        time.sleep(0.5)

    # Playback is a MOMENT, not a state: the clip is short and a media
    # element that reaches its end is paused again, so polling the element
    # can miss the whole run. The probe latches what the DOM's own element
    # did: played (not paused, time advanced), ended (reached its end in
    # place) or reset (the element was replaced or detached after playback
    # started). Playing an unread row triggers a panel re-render at
    # playback start, and the panel's morph swap only does its job if that
    # re-render keeps the row's audio element alive: hearing the clip
    # through to its end is what this check pins.
    PLAY_PROBE_INSTALL = """
        var uuid = arguments[0];
        var id = 'vm-audio-' + uuid;
        var probe = window.__vmPlayProbe = {
            events: [], played: 0, ended: 0, reset: 0, started: 0,
        };
        probe.t0 = performance.now();
        var now = function () {
            return Math.round(performance.now() - probe.t0);
        };
        var place = function (node) {
            return node ? node.nodeName + (node.id ? '#' + node.id : '') : 'none';
        };
        var mark = function (type, el) {
            var where = '';
            if (el && !el.isConnected) {
                where = '(detached in ' + place(el.parentNode) + ')';
            }
            probe.events.push(now() + ':' + type + where);
        };
        var latch = function (el) {
            if (probe.played || document.getElementById(id) !== el) return;
            if (el.isConnected && !el.paused && el.currentTime > 0) {
                probe.played = now();
            }
        };
        var interrupt = function () {
            if (probe.started && !probe.ended && !probe.reset) probe.reset = now();
        };
        var wire = function (el) {
            probe.orig = el;
            ['play', 'playing', 'pause', 'ended', 'emptied', 'abort', 'error']
                .forEach(function (type) {
                    el.addEventListener(type, function () {
                        mark(type, el);
                        latch(el);
                        if (type === 'play' || type === 'playing') {
                            probe.started = now();
                        }
                        if (type === 'ended' && document.getElementById(id) === el) {
                            probe.ended = now();
                        }
                        if (type === 'emptied' || type === 'abort') interrupt();
                    });
                });
            el.addEventListener('timeupdate', function () { latch(el); });
        };
        wire(document.getElementById(id));
        document.addEventListener('htmx:beforeSwap', function (e) {
            var target = e.detail && e.detail.target;
            if (target && target.id === 'tab-content') {
                probe.events.push(now() + ':beforeSwap');
            }
        });
        document.addEventListener('htmx:afterSwap', function (e) {
            var target = e.detail && e.detail.target;
            if (target && target.id === 'tab-content') {
                probe.events.push(now() + ':afterSwap');
            }
        });
        // A morph runs sync, so the observer batch lands right after it:
        // a removal or insertion touching the panel or this row is the
        // swap re-rendering around the player.
        var watched = function (node) {
            return node.nodeType === 1
                && (node.id === 'voicemail-panel' || node.id === 'vm-' + uuid
                    || node.id === id);
        };
        var rootOf = function (node) {
            while (node && node.parentNode) node = node.parentNode;
            return node;
        };
        new MutationObserver(function (records) {
            for (var i = 0; i < records.length; i++) {
                var touched = Array.prototype.slice.call(records[i].removedNodes)
                    .concat(Array.prototype.slice.call(records[i].addedNodes))
                    .some(watched);
                if (!touched) continue;
                var root = rootOf(probe.orig);
                probe.events.push(
                    now() + ':rerendered orig-root=' + place(root)
                    + ' connected=' + !!(probe.orig && probe.orig.isConnected)
                );
                interrupt();
            }
        }).observe(document.getElementById('tab-content'), {
            childList: true,
            subtree: true,
        });
        probe.timer = setInterval(function () {
            var a = document.getElementById(id);
            if (a && a !== probe.orig) {
                mark('replaced', a);
                if (probe.started) interrupt();
                // swapped before any play: follow the DOM's element
                else wire(a);
            }
            if (a) latch(a);
        }, 100);
        setTimeout(function () { clearInterval(probe.timer); }, 12000);
    """
    PLAY_PROBE_FLAGS = """
        var p = window.__vmPlayProbe;
        return p ? {played: p.played, ended: p.ended, reset: p.reset} : {};
    """
    PLAY_PROBE_TIMELINE = """
        var p = window.__vmPlayProbe;
        if (!p) return 'no probe';
        clearInterval(p.timer);
        var flags = 'played=' + p.played + ' ended=' + p.ended + ' reset=' + p.reset;
        return flags + ' events[' + p.events.join(' ') + ']';
    """

    def probe_timeline() -> str:
        return driver.execute_script(PLAY_PROBE_TIMELINE) or ""

    try:
        driver.execute_script(PLAY_PROBE_INSTALL, "e2e-live-uuid")
        click_retry("[data-vm-play='e2e-live-uuid']")
        wait(
            driver,
            lambda d: d.execute_script(
                "var p = window.__vmPlayProbe; return !!(p && (p.ended || p.reset));"
            ),
            timeout=15,
        )
        flags = driver.execute_script(PLAY_PROBE_FLAGS)
        heard = (
            bool(flags.get("played"))
            and bool(flags.get("ended"))
            and not flags.get("reset")
        )
        # The timeline rides every failure: the flags say the run was cut,
        # the events say who cut it.
        detail = f"flags={flags}" if heard else f"flags={flags} {probe_timeline()}"
        c.ok("J-vm live recording plays", heard, detail)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-vm live recording plays",
            False,
            f"{str(err)[:80] or 'timeout'} {probe_timeline()}",
        )

    try:
        # First play of an unread row is the read receipt: the shell posts
        # it and the morph re-renders chip, toggle and count line from the
        # PBX. With no unread row left the bulk action goes away.
        wait(
            driver,
            settled("e2e-live-uuid", read=True, read_all=False),
            timeout=15,
        )
        c.ok("J-vm playing an unread row marks it read on the PBX", True)
        shot("voicemail-desktop-read.png")
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-vm playing an unread row marks it read on the PBX",
            False,
            f"{str(err)[:120]} pbx={pbx_states()} dom={row_read('e2e-live-uuid')}",
        )

    try:
        # The toggle names the state it will SET: on a read row that is
        # "Mark unread", and the PBX must follow the click back.
        click_retry("#vm-read-e2e-live-uuid")
        wait(
            driver,
            settled("e2e-live-uuid", read=False, read_all=True),
            timeout=15,
        )
        c.ok("J-vm row toggle marks the live message unread again", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-vm row toggle marks the live message unread again",
            False,
            f"{str(err)[:120]} pbx={pbx_states()} dom={row_read('e2e-live-uuid')}",
        )

    try:
        click_retry("#voicemail-panel .wp-vm-read-all")
        wait(
            driver,
            lambda d: (
                bool(pbx_states())
                and all(state is True for state in pbx_states().values())
                and not read_all_buttons(d)
                and not d.find_elements("css selector", "#voicemail-panel .wp-unread")
            ),
            timeout=15,
        )
        c.ok("J-vm Mark all read holds every message read on the PBX", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok(
            "J-vm Mark all read holds every message read on the PBX",
            False,
            f"{str(err)[:120]} pbx={pbx_states()}",
        )

    try:
        # Toasts live 6s and dedup identical consecutive messages: the
        # "exactly once" contract is the PEAK count over a full settle
        # window, one above the pre-click baseline and never two.
        before = len(driver.find_elements("css selector", "#toasts .toast"))
        click_retry("[data-vm-play='e2e-dead-uuid']")
        wait(
            driver,
            lambda d, b=before: (
                len(d.find_elements("css selector", "#toasts .toast")) > b
            ),
            timeout=15,
        )
        peak = before + 1
        settle = time.monotonic() + 7
        while time.monotonic() < settle:
            peak = max(
                peak, len(driver.find_elements("css selector", "#toasts .toast"))
            )
            time.sleep(0.2)
        c.ok(
            "J-vm dead recording toasts exactly once",
            peak == before + 1,
            f"peak={peak} before={before}",
        )
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-vm dead recording toasts exactly once", False, str(err)[:120])

    # htmx asks hx-confirm through window.confirm at request time:
    # override it instead of racing switch_to.alert.
    driver.execute_script("window.confirm = function () { return true; };")
    for uuid, label in (("e2e-live-uuid", "live"), ("e2e-dead-uuid", "dead")):
        try:
            click_retry(f"button[hx-post^='/voicemail/delete'][hx-post*='uuid={uuid}']")
            wait(
                driver,
                lambda d, u=uuid: (
                    not d.find_elements("css selector", f"[data-vm-play='{u}']")
                ),
                timeout=15,
            )
            c.ok(f"J-vm delete removes the {label} row", True)
        except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
            c.ok(f"J-vm delete removes the {label} row", False, str(err)[:120])
    try:
        wait(
            driver,
            lambda d: d.find_elements(
                "css selector", "#voicemail-panel .wp-empty-state"
            ),
        )
        c.ok("J-vm empty state after the last delete", True)
    except Exception as err:  # noqa: BLE001 - journey assertion failure, not control flow
        c.ok("J-vm empty state after the last delete", False, str(err)[:120])


def self_test() -> int:
    failures = 0
    total = 0

    def check(name: str, ok: bool) -> None:
        nonlocal failures, total
        total += 1
        print(f"  [{'ok' if ok else 'FAIL'}] {name}")
        if not ok:
            failures += 1

    body, ctype = multipart_body([("to", "+123"), ("body", "hi")])
    check(
        "multipart shape",
        ctype.startswith("multipart/form-data; boundary=")
        and b'name="to"\r\n\r\n+123' in body,
    )
    check("free port binds", isinstance(free_port(), int))
    tab_card = {
        "bg": "rgba(0, 0, 0, 0)",
        "color": "x",
        "radius": "0px",
        "borderWidth": "0px",
    }
    island_badge = {
        "bg": "y",
        "color": "x",
        "radius": "999px",
        "borderWidth": "1px",
    }
    scoped = {
        "surface": "rgb(20, 23, 29)",
        "islandCard": {
            "bg": "rgb(20, 23, 29)",
            "color": "x",
            "radius": "16px",
            "borderWidth": "1px",
        },
        "tabCard": tab_card,
        "islandBadge": island_badge,
        "tabBadge": {"bg": "y", "color": "x", "radius": "0px", "borderWidth": "0px"},
    }
    check("scope verdict accepts a scoped cascade", scope_verdict(scoped)[0])
    leaked = dict(scoped)
    leaked["tabCard"] = dict(tab_card, bg="rgb(20, 23, 29)")
    check("scope verdict rejects a leaked card", not scope_verdict(leaked)[0])
    unstyled = dict(scoped)
    unstyled["islandBadge"] = dict(island_badge, radius="0px")
    check(
        "scope verdict rejects an unstyled island badge", not scope_verdict(unstyled)[0]
    )
    check(
        "scope verdict reports a missing shell", not scope_verdict({"error": "no"})[0]
    )
    styled_dot = {
        "sseDot": {
            "position": "fixed",
            "width": "9.6px",
            "radius": "9999px",
            "parent": "BODY",
            "insideIsland": False,
        }
    }
    check("dot verdict accepts the body-level fixed dot", dot_verdict(styled_dot)[0])
    check("dot verdict reports a missing dot", not dot_verdict({"sseDot": None})[0])
    unstyled_dot = {
        "sseDot": dict(
            styled_dot["sseDot"], position="static", width="auto", radius="0px"
        )
    }
    check(
        "dot verdict rejects an unstyled (mis-scoped) dot",
        not dot_verdict(unstyled_dot)[0],
    )
    displaced_dot = {
        "sseDot": dict(styled_dot["sseDot"], parent="ASIDE", insideIsland=True)
    }
    check(
        "dot verdict rejects a dot moved inside the island",
        not dot_verdict(displaced_dot)[0],
    )
    clean_actions = {
        "vw": 1280,
        "docW": 1280,
        "rows": [
            {"id": "vm-a", "clipped": 0, "lines": 2, "callerClipped": False},
            {"id": "vm-b", "clipped": 0, "lines": 1, "callerClipped": False},
        ],
    }
    check(
        "actions verdict accepts two in-panel lines", actions_verdict(clean_actions)[0]
    )
    three_lines = {
        "vw": 1280,
        "docW": 1280,
        "rows": [{"id": "vm-a", "clipped": 0, "lines": 3, "callerClipped": False}],
    }
    check(
        "actions verdict rejects a third action line",
        not actions_verdict(three_lines)[0],
    )
    cut_caller = {
        "vw": 1280,
        "docW": 1280,
        "rows": [{"id": "vm-a", "clipped": 0, "lines": 2, "callerClipped": True}],
    }
    check(
        "actions verdict rejects a truncated caller label",
        not actions_verdict(cut_caller)[0],
    )
    sideways = {
        "vw": 390,
        "docW": 541,
        "rows": [{"id": "vm-a", "clipped": 0, "lines": 2, "callerClipped": False}],
    }
    check("actions verdict rejects sideways scroll", not actions_verdict(sideways)[0])
    healthy_playback = {
        "played": 1,
        "ended": 1,
        "pauses": 0,
        "jumps": 0,
        "error": 0,
        "emptied": 0,
        "loads": 1,
        "swaps": 2,
        "same": True,
        "last": 60.0,
        "samples": [
            {"why": "swap", "t": 6.1, "paused": False, "same": True},
            {"why": "swap", "t": 12.2, "paused": False, "same": True},
            {"why": "ended", "t": 60.0, "paused": True, "same": True},
        ],
    }
    check(
        "playback verdict accepts a clip that runs through two nudges",
        playback_verdict(healthy_playback)[0],
    )
    restarted = dict(healthy_playback, loads=2, jumps=1, ended=0, last=0.0)
    check(
        "playback verdict rejects a clip restarted by a swap",
        not playback_verdict(restarted)[0],
    )
    paused = dict(healthy_playback, pauses=1)
    check(
        "playback verdict rejects a clip paused by a swap",
        not playback_verdict(paused)[0],
    )
    replaced = dict(healthy_playback, same=False)
    check(
        "playback verdict rejects a replaced audio element",
        not playback_verdict(replaced)[0],
    )
    unnudged = dict(healthy_playback, swaps=0, samples=[])
    check(
        "playback verdict rejects a run whose nudges never landed",
        not playback_verdict(unnudged)[0],
    )
    # The total is counted, never written down: a hardcoded one reported
    # 11 passes over 11 checks while checks were being added.
    print(f"self-test: {total - failures} passed, {failures} failed")
    return 1 if failures else 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--bin", help="webphone binary to boot (default: go build)")
    parser.add_argument("--base", help="drive an already-running server")
    parser.add_argument("--self-test", action="store_true", help="pure helpers only")
    parser.add_argument("--keep", action="store_true", help="keep the datadir")
    parser.add_argument(
        "--shots",
        metavar="DIR",
        help="save voicemail UI screenshots into DIR"
        " (unread desktop/mobile, read desktop)",
    )
    args = parser.parse_args()

    if args.self_test:
        return self_test()

    binary = args.bin
    workdir = tempfile.mkdtemp(prefix="webphone-workflow-e2e-")
    stop_server: Callable[[], None] | None = None
    pbx: FakePBX | None = None
    base = args.base
    domain_base = ""
    port: int | None = None
    if base:
        print(f"workflow e2e against {base}")
    else:
        if not binary:
            binary = f"{workdir}/webphone-bin"
            print(f"building {binary} ...")
            build = subprocess.run(  # nosec - argv-list (no shell) build of the binary under test; go resolves via PATH
                ["go", "build", "-o", binary, "./cmd/webphone"],
                capture_output=True,
                text=True,
                check=False,
            )
            if build.returncode != 0:
                print(f"build failed: {build.stderr[:400]}", file=sys.stderr)
                return 2
        # The SIP directory passwords: one file per extension (the
        # session needs the password), and the SAME word is the directory
        # password the PBX stand-in answers, because the server proves
        # every login against it over the event socket.
        sip_password = "pw"  # nosec B105 - fixture credential for the self-booted test server
        for ext in FakePBX.EXTENSIONS:
            with open(f"{workdir}/sip-password-{ext}", "w", encoding="utf-8") as handle:
                handle.write(sip_password)
        # The PBX stand-in must be up FIRST: the server directory-verifies
        # every login against its event socket.
        pbx = FakePBX(
            f"{workdir}/pbx",
            sip_password,
            esl_password="e2e-esl-secret",  # nosec B105 - fixture secret
        ).start()
        # The port is pinned BEFORE boot: the passkey rp_origins must
        # carry the REAL origin (go-webauthn compares scheme+host WITH
        # the non-default port), and the browser needs the same origin
        # granted secure-context treatment for navigator.credentials.
        port = free_port()
        domain_base = f"http://webphone.test:{port}"
        # auth.users folds into passkey mode (the ONE identity home), so
        # the config carries the full passkey half: rp pair + one SIP
        # password file per mapped extension (read per LOGIN, never at
        # boot — fixture paths are enough for the journeys). The file is
        # written HERE because the enroll token must be minted BEFORE
        # boot: the one-shot opens the journal alone, the server joins
        # it after (the smoke's shared-journal ordering — minting against
        # a live server raced the verify 503).
        config = {
            "auth": {
                "users": {
                    "ops@example.org": {
                        "display_name": "Ops User",
                        "extensions": ["1001", "1002"],
                        "admin": True,
                    }
                },
                "extension_password_files": {
                    "1001": f"{workdir}/sip-password-1001",
                    "1002": f"{workdir}/sip-password-1002",
                },
                "passkey": {
                    "rp_id": "webphone.test",
                    "rp_origins": [domain_base],
                },
            },
            "identities": {
                "1001": "+49 30 1110001",
                "1002": "+49 30 1110002",
            },
        }
        config_path = f"{workdir}/config-{port}.json"
        with open(config_path, "w", encoding="utf-8") as handle:
            json.dump(config, handle)
        token = ""  # nosec B105 - placeholder until mint_enroll_token returns the one-shot token
        try:
            token = mint_enroll_token(
                binary,
                config_path,
                f"{workdir}/data-{port}",
                f"127.0.0.1:{port}",
                "ops@example.org",
            )
        except Exception as err:  # noqa: BLE001 - pre-boot step, judged as a check below
            print(f"workflow e2e: enroll mint failed before boot: {err}")
        _, base, datadir, stop_server = boot(
            binary,
            workdir,
            port=port,
            env_extra={
                "WEBPHONE_CONFIG": config_path,
                "WEBPHONE_DIAL__COOLDOWN": "2m",
                **pbx.env(),
            },
        )
        print(f"workflow e2e against {base} (datadir {datadir})")
    c = Check()
    seed = Seed(base)
    try:
        seed.login()
        seed.send("+441632960801", "workflow seed outbound")
        seed.hook_inbound("+441632960802", "workflow seed inbound")
        seed.save_snippet("workflow snippet body")
        seed.save_contact("Workflow Seed", "+441632960803")

        driver = make_driver(domain_base if port else "")
        try:
            # J1 logs the BROWSER in through the real front door; the seed
            # session (HTTP-side) only created the data — same extension,
            # same store, so the browser session sees every seeded row.
            journey_login_front_door(driver, base, c)
            journey_tab_navigation(driver, base, c)
            journey_composer_send(driver, base, c, "workflow browser send")
            journey_live_inbound(
                driver, base, c, "+441632960804", "workflow live inbound"
            )
            journey_thread_pin(driver, base, c)
            journey_snippet_fill(driver, base, c, "workflow snippet body")
            journey_contacts(driver, base, c, "Browser Contact", "+441632960805")
            journey_palette(driver, base, c)
            journey_island_scope(driver, base, c)
            journey_styled_404(driver, base, c)
            journey_language_cookie(driver, base, c)
            # The ownership-model journeys (config-file boot: the admin
            # flag, two owned lines with DIDs, the passkey rp pair) and
            # the dial-gate + voicemail lanes (env + the PBX stand-in) need
            # THIS harness's boot config — an externally driven --base
            # server owes them nothing, so they run only on the self-booted
            # lane. Every lane is isolated: one crash must never orphan
            # the rest (the first full run's ElementNotInteractable lesson).
            if stop_server is not None:

                def attempt(name: str, fn) -> None:
                    try:
                        fn()
                    except Exception as err:  # noqa: BLE001 - journey isolation, not control flow
                        c.ok(name, False, str(err)[:160])

                c.ok("J-passkey CLI mints the enroll token", bool(token), token[:24])
                if token:
                    attempt(
                        "J-passkey ceremonies",
                        lambda: journey_passkey(
                            driver, domain_base, c, token, "ops@example.org"
                        ),
                    )

                    def admin_lane() -> None:
                        thread_id = _first_thread_id(driver, domain_base)
                        journey_admin(driver, domain_base, c, thread_id)

                    attempt("J-admin lane", admin_lane)
                    attempt(
                        "J-switch lane",
                        lambda: journey_line_switcher(driver, domain_base, c),
                    )
                attempt(
                    "J-dial lane",
                    lambda: journey_dial_gate(driver, base, c, seed, "+441632960999"),
                )
                # The lane reads the stand-in's mailbox as the PBX's truth,
                # so it rides the self-booted boot (phone_api is set there).
                if pbx is not None:
                    attempt(
                        "J-vm lane",
                        lambda: journey_voicemail(
                            driver, base, c, pbx, shots=args.shots
                        ),
                    )
        finally:
            driver.quit()
    finally:
        if pbx is not None:
            pbx.stop()
        if stop_server is not None:
            stop_server()
        if not args.keep:
            shutil.rmtree(workdir, ignore_errors=True)

    print(f"workflow e2e: {c.passed} passed, {len(c.failures)} failed")
    for failure in c.failures:
        print(f"  FAILED: {failure}")
    return 1 if c.failures else 0


if __name__ == "__main__":
    sys.exit(main())
