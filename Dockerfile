# syntax=docker/dockerfile:1

# ---------- 构建阶段 ----------
FROM golang:1.25-alpine AS builder

WORKDIR /src

# 纯标准库项目：无 cgo、无第三方依赖，编译出完全静态的单文件二进制
ENV CGO_ENABLED=0

COPY go.mod ./
COPY main.go page.html ./
RUN go build -trimpath -ldflags="-s -w" -o /out/mx-keygen-web .

# ---------- 运行阶段 ----------
# 二进制是静态链接的，scratch 即可运行，最终镜像只有几 MB
FROM scratch

COPY --from=builder /out/mx-keygen-web /mx-keygen-web

EXPOSE 8080

ENTRYPOINT ["/mx-keygen-web"]
CMD ["-addr", ":8080"]
