# ect-lift：Go 涡流探头提离阻抗核算（CLI + HTTP）

ect-lift 是 Go 实现的涡流探头提离阻抗核算工具，提供 **CLI 子命令**与 **HTTP JSON API** 两种入口。读入线圈频率、电导率、磁导率、提离与等效线圈参数，在归一化阻抗平面上输出 ReZ、ImZ 与趋肤深度 δ=√(2/ωμσ)，并分离提离轨迹与缺陷轨迹方向。

## 构建 / 运行 / 测试

```text
go build ./...
go run . serve -addr :8080
go run . plane example/al-plate.json
go test ./...
```

HTTP 路由：`GET /health`；`POST /api/plane`、`/api/scan`、`/api/defect`、`/api/check`（请求体为算例 JSON）。CLI 子命令见项目 `README.md`。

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
docker run -d -P --name ect-lift-b14 <image-name>:latest
curl -sS http://127.0.0.1:$(docker port ect-lift-b14 8080/tcp | head -1 | sed 's/.*://')/health
```
