#FROM golang:1.24 AS builder
#WORKDIR /app
#COPY go.mod go.sum ./
#RUN go mod download
#COPY . .
#RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./cmd/
#FROM alpine:3.20
#WORKDIR /app
#COPY --from=builder /app/myapp .
#EXPOSE 8080
#CMD ["./myapp"]

FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY . .
RUN swag init -g cmd/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o tasks ./cmd/main.go
FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/tasks .
COPY --from=builder /app/docs ./docs

EXPOSE 8080 6060
CMD ["./tasks"]


