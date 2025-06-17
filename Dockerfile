# -----------------------------------------------------------------------------
# 构建阶段
# 使用一个官方的Go镜像作为构建环境。
# -----------------------------------------------------------------------------
FROM golang:1.22-bookworm AS builder

# 设置工作目录
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    libsqlite3-dev \
    # libpq-dev # 如果需要PostgreSQL的CGO驱动，取消注释
    && rm -rf /var/lib/apt/lists/*

# 拷贝 go.mod 和 go.sum，并下载依赖
# 这一步单独进行是为了利用Docker的缓存机制。
# 如果go.mod/go.sum没有变化，Docker会使用缓存的层，避免重新下载依赖。
COPY go.mod .
COPY go.sum .
RUN go mod download

# 拷贝所有Go源代码
COPY . .

# 构建Go应用程序
# -o output_name: 指定输出的可执行文件名称
# -ldflags "-s -w": 减少可执行文件的大小
#   -s: 去除符号表
#   -w: 去除DWARF调试信息
# CGO_ENABLED=0: 禁用CGO，确保生成静态链接的二进制文件，这样就不依赖于系统库，
#                使得最终的运行镜像可以更小（例如使用scratch或alpine）。
ENV CGO_ENABLED=1
ENV GOOS=linux
RUN go build -o myapp .

# -----------------------------------------------------------------------------
# 运行阶段
# 使用一个更小的基础镜像来运行应用程序。
# alpine 是一个非常小的Linux发行版，通常是Go程序的理想选择。
# -----------------------------------------------------------------------------
FROM debian:bookworm-slim

# 设置工作目录
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    libsqlite3-0 \
    # libpq5 # 如果需要PostgreSQL的CGO驱动，取消注释
    && rm -rf /var/lib/apt/lists/*

# 将构建阶段生成的可执行文件拷贝到运行阶段的镜像中
COPY --from=builder /app/myapp .
COPY --from=builder /app/cert.pem .
COPY --from=builder /app/key.pem .

# 暴露应用程序监听的端口（如果需要）
# 例如，如果你的Go Web应用在8080端口监听
EXPOSE 1324

# 定义容器启动时执行的命令
CMD ["./myapp"]

