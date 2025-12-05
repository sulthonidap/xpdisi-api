FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY go.sum .
RUN go mod tidy
COPY . .
RUN go get github.com/shopspring/decimal
RUN go build -o bin/xpdisi-api

FROM alpine:3.18.4
COPY --from=builder /app/bin/xpdisi-api .
COPY .env.* .
RUN apk add --no-cache tzdata
EXPOSE 8003
CMD ["./xpdisi-api"]
