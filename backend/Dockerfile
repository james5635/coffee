# Runtime-only image. Jenkins runs `task build` before `task deploy:api`,
# producing the API binary copied here; no Go toolchain or compilation in Docker.
FROM alpine:3@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S koffchak \
    && adduser -S -G koffchak koffchak

COPY coffee-api /usr/local/bin/koffchak

WORKDIR /app
USER koffchak

EXPOSE 8030

CMD ["koffchak", "--host", "0.0.0.0", "--port", "8030"]
