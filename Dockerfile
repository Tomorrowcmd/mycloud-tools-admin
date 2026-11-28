FROM alpine:latest

# 安装 HTTPS 根证书（保障汇率等外部 HTTPS 请求正常）和时区数据
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

# 复制交叉编译好的 Linux 可执行文件
COPY mycloud-tools-admin /app/mycloud-tools-admin
RUN chmod +x /app/mycloud-tools-admin && mkdir -p /app/data

EXPOSE 9020

# 必须使用数组格式（exec form），保证容器停止时 Go 进程能收到 SIGTERM 完成 SQLite WAL 落盘
CMD ["./mycloud-tools-admin"]