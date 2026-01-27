FROM golang:1.25.0 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

# Собираем HTTP API
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o ./app cmd/app/main.go
# Собираем Worker
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o ./worker cmd/worker/main.go

FROM alpine:latest

COPY --from=builder /app/app /app
COPY --from=builder /app/worker /worker
COPY config/config.yaml /config.yaml

CMD ["/app"]