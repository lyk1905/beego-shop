FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/beego-shop .

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -g 10001 -S appuser \
    && adduser -u 10001 -S -G appuser -H -s /sbin/nologin appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appuser /out/beego-shop /app/beego-shop
COPY --chown=appuser:appuser conf ./conf
COPY --chown=appuser:appuser views ./views
COPY --chown=appuser:appuser static ./static

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/v1/health | grep -q '"status":"ok"' || exit 1

ENTRYPOINT ["/app/beego-shop"]
