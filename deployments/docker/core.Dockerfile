FROM golang:1.25-alpine AS builder

RUN apk add --no-cache tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

RUN go install github.com/swaggo/swag/cmd/swag@v1.16.6

COPY . .

RUN swag init -g cmd/core/main.go

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/core ./cmd/core/main.go

# --- Runner ---
FROM alpine:3.24
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /
COPY --from=builder /bin/core /core
EXPOSE 8080
CMD ["/core", "-f=/config"]