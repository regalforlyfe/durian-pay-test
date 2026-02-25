FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=1 go build -o bin/server main.go

FROM alpine:latest
RUN apk add --no-cache libc6-compat
WORKDIR /app
COPY --from=builder /app/bin/server .
COPY --from=builder /app/env.sample .env
COPY openapi.yaml /openapi.yaml

EXPOSE 8080
CMD ["./server"]
