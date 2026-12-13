FROM scratch

COPY --chmod=0555 dist/linux/k6/k6 /usr/local/bin/k6
COPY --chmod=0444 load/k6/todo-lifecycle.js /scripts/todo-lifecycle.js
COPY dist/linux/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --chown=12345:12345 dist/linux/k6/home/k6 /home/k6
COPY --chown=12345:12345 dist/linux/k6/tmp /tmp

ENV HOME=/home/k6
USER 12345:12345
WORKDIR /home/k6
ENTRYPOINT ["/usr/local/bin/k6", "run", "--summary-mode=full", "/scripts/todo-lifecycle.js"]
