#!/usr/bin/env python3
"""Measure process launch to HTTP readiness without running a load test."""

import datetime
import hashlib
import json
import os
from pathlib import Path
import socket
import statistics
import subprocess
import sys
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parent.parent
os.chdir(ROOT)
INTERVAL = 0.010
REPETITIONS = 10
TELEMETRY_EXPORT_WAIT_SECONDS = 6
PORT = int(os.environ.get("APP_PORT", "18080"))
JAVA = Path.home() / ".sdkman/candidates/java/current/bin/java"


def port_in_use():
    with socket.socket() as sock:
        sock.settimeout(0.2)
        return sock.connect_ex(("127.0.0.1", PORT)) == 0


def response_ok(path):
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{PORT}{path}", timeout=0.25) as response:
            return response.status == 200
    except (OSError, urllib.error.URLError):
        return False


def stop_process(process):
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()


def main():
    if port_in_use():
        raise RuntimeError(f"Port {PORT} is already in use; no process was stopped")
    database = os.environ.get("POSTGRES_DB", "todo_benchmark")
    username = os.environ.get("POSTGRES_USER", "benchmark")
    password = os.environ["POSTGRES_PASSWORD"]
    secret = os.environ["JWT_SECRET"]
    host = os.environ.get("POSTGRES_HOST", "127.0.0.1")
    db_port = os.environ.get("POSTGRES_PORT", "5432")
    processors = os.environ.get("APP_PROCESSORS", str(os.cpu_count()))
    pool_min = os.environ.get("DB_POOL_MIN_CONNS", "4")
    pool_max = os.environ.get("DB_POOL_MAX_CONNS", "32")
    out = ROOT / "results" / ("startup-" + datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ"))
    out.mkdir(parents=True, exist_ok=False)
    config = {
        "spring-jvm": ([str(JAVA), "-Dorg.apache.commons.logging.LogFactory=org.apache.commons.logging.impl.Slf4jLogFactory", "-XX:+UseG1GC", "-XX:MaxRAMPercentage=75.0", f"-XX:ActiveProcessorCount={processors}", "-jar", "dist/local/spring-jvm/app.jar"], "/actuator/health/readiness", "dist/local/spring-jvm/app.jar"),
        "spring-native": (["dist/local/spring-native/todo-api", f"-XX:ActiveProcessorCount={processors}"], "/actuator/health/readiness", "dist/local/spring-native/todo-api"),
        "go": (["dist/local/go/todo-api"], "/readyz", "dist/local/go/todo-api"),
    }
    records = []
    result = {"description": "Process launch to first successful readiness HTTP response", "interval_ms": 10, "repetitions": REPETITIONS, "telemetry_export_interval_ms": 5000, "telemetry_export_wait_seconds": TELEMETRY_EXPORT_WAIT_SECONDS, "db_pool_min": pool_min, "db_pool_max": pool_max, "processors": processors, "artifacts_sha256": {name: hashlib.sha256(Path(path).read_bytes()).hexdigest() for name, (_, _, path) in config.items()}, "runs": records}
    def save():
        (out / "startup.json").write_text(json.dumps(result, indent=2) + "\n")

    # Rotate order between rounds to reduce a fixed-order bias.
    names = list(config)
    for repetition in range(REPETITIONS):
        for name in names[repetition % 3:] + names[:repetition % 3]:
            if port_in_use():
                raise RuntimeError(f"Port {PORT} is already in use")
            command, path, _ = config[name]
            env = os.environ.copy()
            run_id = f"startup-{name}-{repetition + 1:02d}"
            resource_attributes = env.get("OTEL_RESOURCE_ATTRIBUTES", "")
            instance_attribute = f"service.instance.id={run_id}"
            env.update({"PORT": str(PORT), "OTEL_SERVICE_NAME": "todo-api-" + name, "OTEL_RESOURCE_ATTRIBUTES": ",".join(filter(None, (resource_attributes, instance_attribute))), "OTEL_METRIC_EXPORT_INTERVAL": "5000", "MANAGEMENT_OTLP_METRICS_EXPORT_STEP": "5s", "JWT_SECRET": secret, "JWT_ISSUER": os.environ.get("JWT_ISSUER", "todo-runtime-benchmark"), "DB_POOL_MIN_CONNS": pool_min, "DB_POOL_MAX_CONNS": pool_max})
            if name == "go":
                env.update({"DATABASE_URL": f"postgres://{username}:{password}@{host}:{db_port}/{database}?sslmode=disable", "GOMAXPROCS": processors})
            else:
                env.update({"DATABASE_URL": f"jdbc:postgresql://{host}:{db_port}/{database}?sslmode=disable&gssEncMode=disable", "DATABASE_USER": username, "DATABASE_PASSWORD": password})
            log = out / f"{name}-{repetition + 1}.log"
            record = {"candidate": name, "repetition": repetition + 1, "run_id": run_id, "started_at_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(), "status": "failed"}
            records.append(record)
            with log.open("w") as logfile:
                started = time.monotonic_ns()
                process = subprocess.Popen(command, env=env, stdout=logfile, stderr=subprocess.STDOUT)
                try:
                    deadline = time.monotonic() + 120
                    next_probe = time.monotonic()
                    while time.monotonic() < deadline:
                        if process.poll() is not None:
                            raise RuntimeError(f"{name} exited with status {process.returncode}; see {log}")
                        if response_ok(path):
                            record["readiness_ms"] = round((time.monotonic_ns() - started) / 1_000_000, 2)
                            record["ready_at_utc"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
                            record["status"] = "ready"
                            break
                        next_probe += INTERVAL
                        time.sleep(max(0, next_probe - time.monotonic()))
                    else:
                        raise RuntimeError(f"{name} readiness timed out; see {log}")
                    # Keep the app alive until its startup metrics reach the OTLP collector.
                    time.sleep(TELEMETRY_EXPORT_WAIT_SECONDS)
                finally:
                    stop_process(process)
                    save()
            print(f"{name} #{repetition + 1}: {record['readiness_ms']:.2f} ms", flush=True)
    result["summary_ms"] = {name: {"average": round(statistics.mean(values), 2)} for name in names if (values := [r["readiness_ms"] for r in records if r["candidate"] == name and r["status"] == "ready"])}
    save()
    print(f"Results: {out}", flush=True)


if __name__ == "__main__":
    try:
        main()
    except (KeyError, RuntimeError, OSError) as exc:
        print(f"Startup measurement failed: {exc}", file=sys.stderr)
        sys.exit(1)
