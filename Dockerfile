FROM golang:1.19-alpine as builder

RUN apk add upx

WORKDIR /app

COPY go.* ./
RUN go mod download

COPY . ./

# remove source
RUN rm -rf `ls * | grep -v (/root/bcapi/*.jenkins|/root/bcapi/*.yml|/root/bcapi/*.yaml|/root/bcapi/*.sh)`

# compile and packing
RUN apk add tzdata && \
    CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-w -s" -o main main.go && \
    upx --best --lzma main

# excutable image
FROM alpine as runner

ENV TZ=Asia/Seoul
COPY --from=builder /app/main ./main
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8081
CMD ["/app/main", "-srm=MAFIAAPPAPI", "-sm=DEV", "-lsm=DEV"]

