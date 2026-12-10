#!/usr/bin/env python3
"""Scratch probe (session-created; trash after use): measure the REAL
voicemail row grid + button rects at the J-vm journey's own widths, via the
journey's own boot path (FakePhoneAPI + front-door login + /voicemail)."""

import importlib.util
import json
import os
import sys
import time

_here = os.path.dirname(os.path.abspath(__file__))
_spec = importlib.util.spec_from_file_location(
    "workflow_e2e", os.path.join(_here, "workflow-e2e.py")
)
we = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(we)

BIN = "/tmp/webphone-bin"
WORKDIR = "/tmp/vm-probe"

PROBE = """
    var out = {vw: document.documentElement.clientWidth,
               rootFs: getComputedStyle(document.documentElement).fontSize,
               colW: Math.round(document.querySelector('.wp-main-col').getBoundingClientRect().width),
               rows: []};
    var acts = document.querySelector('.wp-vm-row .wp-row-actions');
    if (acts) {
        var acs = getComputedStyle(acts);
        out.acts = {pl: acs.paddingLeft, pr: acs.paddingRight, gap: acs.gap,
                    wrap: acs.flexWrap, w: Math.round(acts.getBoundingClientRect().width)};
    }
    var btn = document.querySelector('.wp-vm-row .wp-row-actions button');
    if (btn) {
        var bcs = getComputedStyle(btn);
        out.btn = {ml: bcs.marginLeft, mr: bcs.marginRight, fs: bcs.fontSize,
                   padding: bcs.padding, whiteSpace: bcs.whiteSpace};
    }
    Array.prototype.slice.call(document.querySelectorAll('.wp-vm-row')).forEach(function (row) {
        var r = {id: row.id, gtc: getComputedStyle(row).gridTemplateColumns,
                 rowW: Math.round(row.getBoundingClientRect().width)};
        r.btns = Array.prototype.slice.call(row.querySelectorAll('.wp-row-actions button')).map(function (b) {
            var rect = b.getBoundingClientRect();
            return {t: b.textContent.trim().slice(0, 14), w: Math.round(rect.width),
                    h: Math.round(rect.height), top: Math.round(rect.top)};
        });
        var acts = row.querySelector('.wp-row-actions');
        r.actsH = acts ? Math.round(acts.getBoundingClientRect().height) : 0;
        out.rows.push(r);
    });
    return out;
"""


def main() -> int:
    os.makedirs(WORKDIR, exist_ok=True)
    if not os.path.exists(BIN):
        print(f"missing binary {BIN}", file=sys.stderr)
        return 2
    fake = we.FakePhoneAPI().start()
    for ext in ("1001", "1002"):
        with open(f"{WORKDIR}/sip-password-{ext}", "w", encoding="utf-8") as handle:
            handle.write("pw")
    config = {
        "auth": {
            "extension_password_files": {
                "1001": f"{WORKDIR}/sip-password-1001",
                "1002": f"{WORKDIR}/sip-password-1002",
            },
        },
        "identities": {"1001": "+49 30 1110001", "1002": "+49 30 1110002"},
    }
    config_path = f"{WORKDIR}/config.json"
    with open(config_path, "w", encoding="utf-8") as handle:
        json.dump(config, handle)
    _, base, _datadir, stop = we.boot(
        BIN,
        WORKDIR,
        env_extra={
            "WEBPHONE_CONFIG": config_path,
            "WEBPHONE_PHONE_API_URL": fake.base,
        },
    )
    c = we.Check()
    driver = we.make_driver()
    try:
        we.journey_login_front_door(driver, base, c)
        driver.get(base + "/voicemail")
        we.wait(driver, lambda d: d.find_elements("css selector", ".wp-vm-row"))
        time.sleep(1.2)
        for width, height, name in ((0, 0, "desktop"), (390, 844, "mobile"), (360, 740, "narrow")):
            if width:
                driver.set_window_size(width, height)
                time.sleep(0.6)
            data = driver.execute_script(PROBE) or {}
            print(f"=== {name} (vw={data.get('vw')} colW={data.get('colW')} rootFs={data.get('rootFs')}) ===")
            if data.get("acts"):
                print(f"  acts: {data['acts']}")
            if data.get("btn"):
                print(f"  btn:  {data['btn']}")
            for row in data.get("rows", []):
                byline = {}
                for b in row["btns"]:
                    byline.setdefault(b["top"], []).append(b)
                print(f"  row {row['id']}: rowW={row['rowW']} gtc={row['gtc']} lines={len(byline)} actsH={row.get('actsH')}")
                for top in sorted(byline):
                    names = [f"{b['t'] or 'star'}({b['w']}x{b['h']})" for b in byline[top]]
                    print(f"    @{top}: {' + '.join(names)}")
                for btn in row["btns"]:
                    print(f"    {btn['w']:>4}  {btn['t']}")
        driver.set_window_size(1280, 900)
    finally:
        driver.quit()
        stop()
        fake.stop()
    print("probe done")
    return 0


if __name__ == "__main__":
    sys.exit(main())
