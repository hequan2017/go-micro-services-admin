# 后端三个服务（admin-api、system.rpc、example.rpc）共用的镜像。
# 第一阶段编译出三个静态二进制，第二阶段放进一个干净的 alpine 里运行。
#
# 构建上下文是仓库根目录（go.mod 在 backend/ 下，配置模板在 deploy/config/ 下）：
#   docker build -f deploy/Dockerfile -t goms/backend .
# 或者直接用 compose：docker compose --profile app build
FROM golang:1.27-alpine AS build

# 依赖先下好：只改代码、不动 go.mod 时这一层走缓存
WORKDIR /src
# 拉模块用的代理，国内网络可以换成 https://goproxy.cn,direct
ARG GOPROXY=https://proxy.golang.org,direct
# 纯 Go，不需要 cgo，编出来的是静态二进制，放到 alpine 里直接能跑
ENV CGO_ENABLED=0 GOPROXY=${GOPROXY}
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
# -trimpath 去掉编译机的路径，-s -w 去掉符号表和调试信息
RUN go build -trimpath -ldflags="-s -w" -o /out/system-rpc ./rpc/system \
 && go build -trimpath -ldflags="-s -w" -o /out/example-rpc ./rpc/example \
 && go build -trimpath -ldflags="-s -w" -o /out/admin-api ./api/admin

FROM alpine:3.22
# tzdata：compose 里设了 TZ 之后进程才按本地时区算时间。库里存的是不带时区的本地时间，
# 应用和 MySQL 的时区必须一致，否则新写进去的时间和原来的差几个小时
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/ ./
# 部署用的配置模板，值从环境变量读取；哪个服务加载哪个文件由 compose 里的 command 指定
COPY deploy/config/ etc/
USER app
