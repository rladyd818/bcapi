FROM golang:1.18-alpine3.16 as builder

RUN mkdir /app
RUN mkdir -p /upload

WORKDIR /app

COPY go.* ./
RUN go mod tidy && go mod vendor

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o bin/main cmd/server/main.go

### Executable Image
FROM alpine

COPY --from=builder /app/bin/main ./main

# 3306 5433 7050 7051 7054 5984
EXPOSE 8081
ENTRYPOINT [ "./main", "MAFIAAPPAPI", "REL" ]