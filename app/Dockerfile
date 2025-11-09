FROM golang:1.25.2

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build

EXPOSE 8080

CMD ["./plata-test"]
