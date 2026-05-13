FROM golang:1.23-alpine

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN go test ./...
RUN go build -o org-api ./cmd/api

EXPOSE 8080

CMD ["./org-api"]
