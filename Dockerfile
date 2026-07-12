FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sso ./cmd/sso

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/sso ./sso
COPY config/docker.yaml ./config/docker.yaml

USER app

EXPOSE 8088

ENV CONFIG_PATH=/app/config/docker.yaml

ENTRYPOINT ["/app/sso"]
