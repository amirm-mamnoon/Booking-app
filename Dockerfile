FROM docker.arvancloud.ir/golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/server ./cmd/api

FROM docker.arvancloud.ir/alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /app/bin/server /app/server

USER app

EXPOSE 8080

ENTRYPOINT ["/app/server"]
