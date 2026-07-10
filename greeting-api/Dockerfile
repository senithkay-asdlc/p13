FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -o /greeting-api ./...

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /greeting-api /app/greeting-api

EXPOSE 9090

ENTRYPOINT ["/app/greeting-api"]
