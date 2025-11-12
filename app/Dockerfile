FROM golang:1.25.2

WORKDIR /app

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/. .

RUN go build

EXPOSE 8080

CMD ["./plata-test"]
