FROM golang:1.24.3-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY . ./
RUN go build -o subscription ./cmd/server

FROM alpine:latest
WORKDIR /app/
COPY --from=builder /app/subscription ./subscription
COPY docs ./docs
COPY .env .
EXPOSE 8080
CMD ["./subscription"]