FROM alpine:latest

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY mycloud-tools-admin /app/mycloud-tools-admin
RUN chmod +x /app/mycloud-tools-admin && mkdir -p /app/data

EXPOSE 9020

CMD ["./mycloud-tools-admin"]
