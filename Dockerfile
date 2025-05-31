FROM golang:1.24-alpine AS builder

RUN mkdir -p /app
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod verify && go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main ./main.go


FROM alpine:3.18.4

RUN mkdir -p /app
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/internal/repository/postgres/migrations ./migrations
RUN adduser -D -g '' appuser && \
    chown -R appuser:appuser /app
USER appuser
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./main"]
