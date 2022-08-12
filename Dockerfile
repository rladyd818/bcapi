FROM golang:1.18

RUN mkdir /app
RUN mkdir -p /upload

WORKDIR /app

COPY go.* ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main main.go

### Executable Image
FROM alpine

COPY --from=builder /app/bin/main ./main

# 3306 5433 7050 7051 7054 5984
EXPOSE 8081
CMD ["/app/main", "MAFIAAPPAPI", "REL"]
#ENTRYPOINT [ "main", "IOTAPI", "REL" ]