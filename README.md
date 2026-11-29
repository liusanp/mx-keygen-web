# mx-keygen-web

Go 实现的 MobaXterm 许可证生成 Web 服务，与原 Python keygen 算法完全兼容。

## 编译成单文件

要求 Go 1.25.5，纯标准库、无 cgo，编译产物是单个静态可执行文件：

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mx-keygen-web .
```

产物 `mx-keygen-web` 已内嵌页面模板，运行时无需任何外部文件。

## 运行

```bash
./mx-keygen-web                 # 默认监听 :8080
./mx-keygen-web -addr :9000     # 指定端口
```

浏览器打开 `http://localhost:8080/`，填写用户名（如 `YG`）和版本号（如 `10.9`），点击生成即可下载 `Custom.mxtpro`。

## 接口

- `GET  /`         —— 表单页面，含字段说明、示例和许可证使用说明
- `POST /generate` —— 表单字段 `username`、`version`，返回 zip 下载 `Custom.mxtpro`

## 许可证文件使用

下载得到的是 zip 包，内含 `Pro.key`。完全退出 MobaXterm，把 `Custom.mxtpro` 放到与 `MobaXterm.exe` 同级的安装目录，重启软件即可。详见页面底部“许可证文件使用说明”。

## Docker

多阶段构建，最终镜像基于 scratch，仅含静态二进制：

```bash
docker build -t mx-keygen-web .
docker run -d --name mx-keygen -p 8080:8080 mx-keygen-web
```

浏览器打开 `http://localhost:8080/`。如需换端口：

```bash
docker run -d --name mx-keygen -p 9000:8080 mx-keygen-web -addr :8080
```
