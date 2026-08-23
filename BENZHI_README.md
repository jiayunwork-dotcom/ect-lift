# ect-lift：涡流探头提离阻抗核算命令行工具

ect-lift 读入线圈频率、电导率、磁导率、提离与等效线圈参数（JSON），在归一化阻抗平面上输出 ReZ、ImZ 与趋肤深度 δ=√(2/ωμσ)，并分离提离轨迹与缺陷轨迹方向。

## 构建 / 运行 / 测试

```text
go build ./...
go run . plane example/al-plate.json
go test ./...
```

其他子命令见项目 `README.md`：`scan`、`defect`、`check`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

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
