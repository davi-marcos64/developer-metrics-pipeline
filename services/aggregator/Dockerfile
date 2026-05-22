FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/aggregator ./cmd

FROM alpine:3.20
RUN adduser -D appuser
USER appuser
COPY --from=builder /bin/aggregator /aggregator
ENTRYPOINT ["/aggregator"]
