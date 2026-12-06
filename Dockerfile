FROM golang:1.27 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /app ./main.go && chmod 755 /app

FROM scratch
COPY --from=builder /app /app
CMD ["/app"]
