FROM alpine:3.22.2
WORKDIR /usr/app

# Install Go
RUN apk update && apk add go redis
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code here to avoid busting the dependecy cache when source code changes
COPY . .

RUN go build -o go-server server.go

EXPOSE 3000

CMD ["sh", "./start.sh"]