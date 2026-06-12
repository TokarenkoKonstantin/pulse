# Stage 1: Build
FROM golang:1.22 AS builder

WORKDIR /app
COPY go.mod ./

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /pulse .

# Stage 2: Minimal runtime
FROM scratch

COPY --from=builder /pulse /pulse

EXPOSE 8080
CMD ["/pulse"]

