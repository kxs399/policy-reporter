FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
# Copy go.sum only if it exists (we don't have external dependencies)
COPY go.su[m] ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o policy-adapter cmd/adapter/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/policy-adapter .

EXPOSE 8080
CMD ["./policy-adapter"]
