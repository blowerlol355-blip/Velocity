# Build Map
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o velocity-server ./cmd/velocity/main.go

# Final Stage (<20MB using Alpine/Scratch)
FROM alpine:3.18

WORKDIR /root/
# Required for BadgerDB
RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/velocity-server .
RUN mkdir -p /root/data/badger

EXPOSE 8080

CMD ["./velocity-server"]
