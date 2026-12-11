FROM golang:latest

WORKDIR /app

COPY go.mod .
COPY main.go .

RUN go build -o /handlingar-api .

EXPOSE 8000

CMD ["/handlingar-api"]