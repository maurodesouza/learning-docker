# ===== Build Stage =====

FROM golang:1.25.0 AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server index.go

# ===== Production Stage =====

FROM scratch
COPY --from=builder /app/server /server
CMD ["./server"]