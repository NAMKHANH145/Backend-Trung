# Paper-fork backend image: only the CLOUD-3 data-path server (cmd/cloud3)
# is built. The upstream platform binaries and stages were removed in the
# paper trim; see docs/PAPER-BACKEND-SLICE.md.
FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/cloud3 ./cmd/cloud3

FROM eclipse-mosquitto@sha256:d12c8f80dfc65b768bb9acecc7ef182b976f71fb681640b66358e5e0cf94e9e9 AS runtime
USER 1883:1883
WORKDIR /app

FROM runtime AS paper
WORKDIR /app
COPY --from=builder /app/cloud3 /app/cloud3
EXPOSE 8080
ENTRYPOINT ["/app/cloud3"]
