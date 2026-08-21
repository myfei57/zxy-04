# DeviceDeploy

DeviceDeploy 是面向企业联网设备群的配置灰度下发平台：运营先发布配置版本，再按设备
分组和区域启动灰度批次，设备应用配置后回传回执，平台跟踪每台设备的确认状态，并
支持暂停、恢复、回滚和对故障设备的暂停隔离。

## 功能

- 设备注册与生命周期管理（注册/暂停/恢复/退役）
- 配置版本（草稿/发布/激活/清理）
- 灰度批次（启动/暂停/恢复/回滚/进度/目标同步）
- 下发任务与设备回执、失败重试
- 分组与区域管理、设备健康探测与离线扫描
- 操作审计与控制台页面

## 运行

```bash
go build -mod=vendor -o devicedeploy ./cmd/devicedeploy
./devicedeploy -addr :8080 -data ./data
```

打开 http://localhost:8080/ 查看控制台总览，/console/devices、
/console/configs、/console/rollouts、/console/audit 分别查看设备、配置、
批次与审计页面。

## 测试

```bash
go test -mod=vendor ./...
```
