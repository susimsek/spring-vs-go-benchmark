# syntax=docker/dockerfile:1.7
FROM scratch

COPY --chmod=0555 dist/linux/go/todo-api /todo-api
COPY --chmod=0555 dist/linux/healthcheck /healthcheck

USER 65532:65532
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/todo-api"]
