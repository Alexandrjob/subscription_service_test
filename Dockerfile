FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod ./go.mod
COPY go.sum ./go.sum
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o main . || { echo "Build failed!"; exit 1; }
RUN ls -l main || { echo "main executable not found!"; exit 1; }

CMD ["./main"]
