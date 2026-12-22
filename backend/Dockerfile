# Multi-stage build: compile a static API binary, the Goose migration CLI and
# the Go seeder, then run them on a minimal image. No ENTRYPOINT so compose.yaml
# can override CMD with `go run .` for local development.
FROM golang:1.27.1-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -o /out/koffchak . \
    && CGO_ENABLED=0 go build -trimpath -o /out/seed ./cmd/seed \
    && go install github.com/pressly/goose/v3/cmd/goose@v3.30.2

FROM alpine:3 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S koffchak \
    && adduser -S -G koffchak koffchak

COPY --from=build /out/koffchak /usr/local/bin/koffchak
COPY --from=build /out/seed /usr/local/bin/seed
COPY --from=build /go/bin/goose /usr/local/bin/goose
COPY --from=build /src/db/migrations /app/db/migrations

WORKDIR /app
USER koffchak

EXPOSE 8030

CMD ["koffchak", "--host", "0.0.0.0", "--port", "8030"]
