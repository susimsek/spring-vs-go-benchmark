FROM grafana/k6:2.4.0

COPY load/k6/todo-lifecycle.js /scripts/todo-lifecycle.js

ENTRYPOINT ["k6", "run", "--summary-mode=full", "/scripts/todo-lifecycle.js"]
