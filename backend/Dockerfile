# Runtime-only image. Jenkins runs `task build` before `task deploy`, producing
# the binaries copied here; no Go toolchain or compilation happens in Docker.
FROM alpine:3

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S koffchak \
    && adduser -S -G koffchak koffchak

COPY coffee-api /usr/local/bin/koffchak
COPY migrate /usr/local/bin/migrate
COPY seed /usr/local/bin/seed
COPY db/migrations /app/db/migrations

WORKDIR /app
USER koffchak

EXPOSE 8030

CMD ["koffchak", "--host", "0.0.0.0", "--port", "8030"]
