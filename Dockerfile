FROM golang:1.25-alpine

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

# Add this line to force a direct connection if proxy fails
ENV GOPROXY=https://proxy.golang.org,direct

RUN go mod download

COPY . .

RUN go build -o server .

EXPOSE 8080

CMD ["./server"]