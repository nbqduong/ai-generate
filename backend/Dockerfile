FROM golang:1.24-alpine

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod ./
RUN go mod download

COPY . .

RUN go mod tidy
RUN go build -o /usr/local/bin/api ./cmd/api

EXPOSE 8080

CMD ["/usr/local/bin/api"]
