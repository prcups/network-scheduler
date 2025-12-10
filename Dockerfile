# 构建阶段：使用 Golang 镜像编译代码
FROM lcr.loongnix.cn/library/golang:1.25.4-alpine AS builder
WORKDIR /workspace
# 复制代码到容器
COPY . .
# 编译调度器二进制文件（根据实际项目结构调整编译命令）
RUN CGO_ENABLED=0 GOOS=linux GOARCH=loong64 go build -a -o networkscheduler main.go

# 运行阶段：使用轻量基础镜像
FROM lcr.loongnix.cn/library/alpine:3.22.0
WORKDIR /
# 从构建阶段复制二进制文件
COPY --from=builder /workspace/networkscheduler .
# 运行调度器
ENTRYPOINT ["/networkscheduler"]
