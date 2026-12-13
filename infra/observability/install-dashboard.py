#!/usr/bin/env python3
"""Install the project dashboards in the local Grafana instance."""

import base64
import copy
import json
import os
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


GRAFANA = Path(__file__).parent / "grafana"
VARIANTS = (
    ("todo-api-spring-jvm", "Todo API - Spring JVM", "todo-api-spring-jvm", "jvm"),
    ("todo-api-spring-native", "Todo API - Spring Native", "todo-api-spring-native", "native"),
    ("todo-api-go-fiber", "Todo API - Go Fiber", "todo-api-go", "go"),
)
GROUPS = (
    ("Service Overview", (13, 14, 47, 63)),
    ("HTTP Metrics", (1, 2, 10, 34, 35, 3, 9, 36, 46, 61, 62)),
    ("Database Metrics", (4, 11, 12, 37, 38, 39, 40, 15, 16, 54, 17, 50, 51, 52, 53)),
    ("Application Caches", (7, 42, 8, 41, 45)),
    ("Runtime", (5, 55, 6, 60, 56, 59, 18, 19, 20, 21, 31, 43, 57, 44, 48, 49, 58, 64, 65)),
)
MIXED_PANELS = {1, 2, 3, 4, 9, 10, 11, 12, 15, 16, 17, 34, 39, 46, 61, 62}


def render_dashboard(template, uid, title, service, runtime):
    dashboard = copy.deepcopy(template)
    dashboard.update(uid=uid, title=title, version=0, templating={"list": []})
    source = {panel["id"]: panel for panel in dashboard["panels"]}
    panels = []
    y = 0
    for row_index, (group, ids) in enumerate(GROUPS, start=1):
        runtime_panels = {
            "jvm": {5, 18, 19, 20, 31, 35, 37, 40, 41, 43, 44, 47, 48, 50, 51, 55, 57},
            "native": {5, 19, 31, 35, 37, 40, 41, 47, 48, 50, 51, 55},
            "go": {6, 21, 36, 38, 45, 47, 49, 52, 53, 54, 56, 58, 59, 60, 64, 65},
        }
        runtime_specific = set.union(*runtime_panels.values())
        selected = [panel_id for panel_id in ids if panel_id not in runtime_specific
                    or panel_id in runtime_panels[runtime]]
        if not selected:
            continue
        panels.append({"id": 100 + row_index, "type": "row", "title": group,
                       "collapsed": False, "gridPos": {"x": 0, "y": y, "w": 24, "h": 1}})
        y += 1
        for index, panel_id in enumerate(selected):
            panel = source[panel_id]
            panel["gridPos"] = {"x": 12 * (index % 2), "y": y + 8 * (index // 2), "w": 12, "h": 8}
            if panel_id in MIXED_PANELS:
                panel["targets"] = [panel["targets"][1 if runtime == "go" else 0]]
            for target in panel.get("targets", []):
                target["expr"] = target["expr"].replace("$service", service)
            panels.append(panel)
        y += 8 * ((len(selected) + 1) // 2)
    dashboard["panels"] = panels
    return dashboard


def render_k6_dashboard(template):
    dashboard = copy.deepcopy(template)
    dashboard.update(uid="todo-api-k6", title="k6 Load Test", version=0)
    source = {panel["id"]: panel for panel in dashboard["panels"]}
    panels = []
    y = 0
    for row_index, (title, ids) in enumerate((
        ("Performance Overview", (27, 24, 26, 30)),
        ("HTTP", (22, 23, 29, 25, 32, 33)),
        ("Checks", (28,)),
    ), start=1):
        panels.append({"id": 200 + row_index, "type": "row", "title": title,
                       "collapsed": False, "gridPos": {"x": 0, "y": y, "w": 24, "h": 1}})
        y += 1
        for index, panel_id in enumerate(ids):
            panel = source[panel_id]
            panel["gridPos"] = {"x": 12 * (index % 2), "y": y + 8 * (index // 2), "w": 12, "h": 8}
            panels.append(panel)
        y += 8 * ((len(ids) + 1) // 2)
    dashboard["panels"] = panels
    return dashboard


def main():
    url = os.environ.get("GRAFANA_URL", "http://127.0.0.1:3000").rstrip("/")
    user = os.environ.get("GRAFANA_ADMIN_USER", "admin")
    password = os.environ.get("GRAFANA_ADMIN_PASSWORD", "admin")
    authorization = base64.b64encode(f"{user}:{password}".encode()).decode()
    template = json.loads((GRAFANA / "dashboard-template.json").read_text())
    dashboards = [render_dashboard(template, *variant) for variant in VARIANTS]
    dashboards.append(render_k6_dashboard(template))
    for dashboard in dashboards:
        (GRAFANA / "dashboards" / f"{dashboard['uid']}.json").write_text(
            json.dumps(dashboard, indent=2) + "\n"
        )
        payload = json.dumps({"dashboard": dashboard, "overwrite": True}).encode()
        request = Request(
            f"{url}/api/dashboards/db",
            data=payload,
            headers={"Authorization": f"Basic {authorization}", "Content-Type": "application/json"},
            method="POST",
        )
        try:
            with urlopen(request, timeout=10) as response:
                result = json.load(response)
        except (HTTPError, URLError) as error:
            raise SystemExit(f"Grafana dashboard installation failed for {dashboard['uid']}: {error}") from error
        print(f"Dashboard ready: {url}{result['url']}")


if __name__ == "__main__":
    main()
