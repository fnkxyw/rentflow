FROM golang:1.25-alpine AS builder
WORKDIR /app
# go.mod/go.sum are at repo root (build context = repo root)
COPY go.mod go.sum ./
RUN go mod download
COPY backend/ ./backend/
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o /rentflow ./backend/cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /rentflow .
COPY --from=builder /app/backend/migrations ./backend/migrations
COPY --from=builder /app/backend/docs/swagger ./backend/docs/swagger
EXPOSE 8080 9090
CMD ["./rentflow"]
