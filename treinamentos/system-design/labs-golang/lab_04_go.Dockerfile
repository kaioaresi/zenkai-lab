FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY lab_04_app.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o app lab_04_app.go

FROM alpine:3.21
WORKDIR /app
COPY --from=builder /app/app .
ENV INSTANCE_ID=solo-go
EXPOSE 8080
CMD ["./app"]
