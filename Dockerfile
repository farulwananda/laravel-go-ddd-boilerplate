# One image for every process of the API: web (the HTTP server), the queue worker and the scheduler.
# docker-compose.yml picks the process per service through docker/entrypoint.sh.
FROM golang:1.27-alpine AS build

WORKDIR /src

# Dependencies first, so a code-only change reuses this layer.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Migrations, seeders and mail views are embedded in the binary; the SQLite driver is pure Go, so CGO stays off.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22

# ca-certificates for DOKU, SMTP2GO and S3 over HTTPS; tzdata for time zones; wget for the healthcheck.
RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S app && adduser -S -G app app

WORKDIR /srv/app

COPY --from=build /out/app ./app
COPY public ./public
COPY docker/entrypoint.sh ./entrypoint.sh
RUN mkdir -p storage/app storage/logs storage/framework \
    && chmod +x entrypoint.sh \
    && chown -R app:app storage

USER app

# Listen on every interface inside the container; the proxy in front reaches port 8000.
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr

EXPOSE 8000

ENTRYPOINT ["./entrypoint.sh"]
CMD ["web"]
