FROM golang:1.19

RUN mkdir /app
RUN mkdir -p /upload

WORKDIR /app

COPY go.* ./
RUN go mod download

COPY . ./

ENV TZ=Asia/Seoul
RUN rm -rf /etc/localtime
RUN ln -s /usr/share/zoneinfo/Asia/Seoul /etc/localtime
RUN CGO_ENABLED=0 GOOS=linux go build -o main main.go
# 3306 5433 7050 7051 7054 5984
EXPOSE 8081
CMD ["/app/main", "-srm=MAFIAAPPAPI", "-sm=REL", "-lsm=REL"]
#ENTRYPOINT [ "main", "IOTAPI", "REL" ]2