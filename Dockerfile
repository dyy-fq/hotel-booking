FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o /hotel-api ./main.go

FROM alpine:3.20

RUN apk add --no-cache sqlite-libs

WORKDIR /app
COPY --from=builder /hotel-api .
COPY seed/ ./seed/
COPY docs/ ./docs/
COPY config.docker.yaml ./config.yaml

RUN mkdir -p /data

EXPOSE 8080

ENTRYPOINT ["./hotel-api"]
