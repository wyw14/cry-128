基于 Go 实现的 MetroSmoke 项目，一款城市轨道隧道火灾烟控、风机与疏散联动服务，协调设备状态、事件恢复和运营页面。

MetroSmoke 提供健康检查、运营总览、设备状态、安全联锁和事件查询 API，并通过本地日志恢复火灾事件、风机、风阀、防火门、照明和备用电源状态。

构建 linux/amd64 镜像：

```bash
./build_benzhi_docker.sh metrosmoke:local linux/amd64
```

构建 linux/arm64 镜像：

```bash
./build_benzhi_docker.sh metrosmoke:arm64 linux/arm64
```

启动服务并映射到本机 `21228` 端口：

```bash
docker run --rm -p 21228:21228 -e METROSMOKE_ADDR=0.0.0.0:21228 metrosmoke:local /metrosmoke
```

容器内执行离线 Go 验证：

```bash
docker run --rm metrosmoke:local bash -c "go test ./... && go build -mod=vendor ./... && go vet ./..."
```

服务启动后可访问 `/healthz`、`/api/operations`、`/api/equipment`、`/api/interlocks`、`/api/incidents` 以及 `/web/` 下的四个运营页面。
