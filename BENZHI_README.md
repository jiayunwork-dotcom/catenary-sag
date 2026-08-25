# catenary-sag：Go 编写的柔索悬链线弧垂核算 Web 求解器，带 HTTP API

catenary-sag 读入档距、两端高差、单位长度重量与水平张力 H，用双曲悬链线闭式解输出弧垂、索长与最低点位置；还支持按目标索长或弧垂比反解张力、温度伸长与 Web 求解器控制台。

## 构建 / 运行 / 测试

```text
go build ./...
go run . sag example/level-span.json
go test ./...
```

Web 求解器：`go run . -http :8080` 后打开 http://localhost:8080。其他子命令（profile / tension / ratio / table / check / version / help）见项目 `README.md`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
