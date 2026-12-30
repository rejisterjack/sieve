"""Exercise a newly built sidecar on loopback, then reopen its log via the CLI."""

import concurrent.futures
import http.client
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import time


def request(port, path, data=None):
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=10)
    try:
        if data is None:
            conn.request("GET", path)
        else:
            conn.request("POST", path, json.dumps(data), {"Content-Type": "application/json"})
        response = conn.getresponse()
        return response.status, json.loads(response.read())
    finally:
        conn.close()


def exercise(binary, folder):
    with socket.socket() as probe:
        probe.bind(("127.0.0.1", 0))
        port = probe.getsockname()[1]
    (folder / "config.yaml").write_text(
        f"listen_addr: 127.0.0.1:{port}\nlog_path: flags.jsonl\n"
        "rules:\n  - category: release_check\n    pattern: 'fixture-flag'\n    risk: blocked\n"
    )
    proc = subprocess.Popen(
        [binary, "serve", "--config", "config.yaml"], cwd=folder,
        env={k: v for k, v in os.environ.items() if k != "PORT"},
    )
    try:
        for _ in range(150):
            if proc.poll() is not None:
                raise RuntimeError("sidecar exited during startup")
            try:
                if request(port, "/healthz") == (200, {"ok": True}):
                    break
            except ConnectionRefusedError:
                pass
            time.sleep(0.1)
        else:
            raise TimeoutError("sidecar readiness")
        status, examples = request(port, "/v1/examples")
        if status != 200 or not examples.get("examples"):
            raise RuntimeError("example catalog missing")

        def send(i):
            text = "fixture-flag" if i % 2 else "ordinary text"
            status, result = request(port, "/v1/scan", {"input": text, "source": f"case-{i}"})
            if status != (403 if i % 2 else 200) or result["ok"] != (i % 2 == 0):
                raise RuntimeError(f"wrong decision for case {i}")

        with concurrent.futures.ThreadPoolExecutor(max_workers=10) as pool:
            list(pool.map(send, range(200)))
    finally:
        if proc.poll() is None:
            proc.terminate()
        try:
            proc.wait(timeout=15)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            raise
    if proc.returncode:
        raise RuntimeError(f"sidecar stopped with {proc.returncode}")
    events = [json.loads(line) for line in (folder / "flags.jsonl").read_text().splitlines()]
    if len(events) != 100 or {row["source"] for row in events} != {f"case-{i}" for i in range(1, 200, 2)}:
        raise RuntimeError("events missing or duplicated")
    cmd = [binary, "logs", "--path", "flags.jsonl", "--risk", "blocked", "--category", "release_check"]
    summary = subprocess.check_output(cmd + ["--summary"], cwd=folder, text=True)
    if "total: 100" not in summary or "release_check: 100" not in summary:
        raise RuntimeError(summary)
    row = json.loads(subprocess.check_output(cmd + ["--limit", "1"], cwd=folder))
    if row["risk"] != "blocked" or "input" in row:
        raise RuntimeError("invalid log detail")
    print("200 decisions, 100 unique flagged events, CLI summary and graceful shutdown passed")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        exercise(str(Path(sys.argv[1]).resolve()), Path(tmp))
