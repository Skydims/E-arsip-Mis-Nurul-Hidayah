# Stage 1: Build Go binary
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Runtime image yang ringan
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/views ./views
COPY --from=builder /app/assets ./assets

RUN mkdir -p /app/uploads/original /app/uploads/encrypted /app/keys

ENV GIN_MODE=release
EXPOSE 8080

CMD ["./server"]
