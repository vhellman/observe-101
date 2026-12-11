FROM golang:latest

WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download

COPY main.go .

RUN go build -o /handlingar-api .

EXPOSE 8000

CMD ["/handlingar-api"]