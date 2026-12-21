# Tesla BLE HTTP Proxy（OpenWrt 车载蓝牙中转扩展版）

基于上游 [wimaha/TeslaBleHttpProxy](https://github.com/wimaha/TeslaBleHttpProxy)（基线 commit `edb47a0`）扩展的本地蓝牙 HTTP → BLE 特斯拉控车与车况查询代理，并附带面向 OpenWrt `aarch64` 节点的 procd 自启配置与交叉编译部署脚本（通过 Tailscale 内网监听，默认端口 `8099`）。

## WX 交流群

用微信扫码加入 **TSL VOICE**，一起交流车机语音助手和蓝牙控车的部署与使用。

<img src="docs/images/wechat-group.png" alt="TSL VOICE 微信交流群二维码" width="300">

二维码在 2026 年 12 月 28 日前有效。

## 目录结构

- `TeslaBleHttpProxy/`：扩展后的 Go HTTP → BLE 代理源码（新增 41 个 BLE 原生控车指令与 8 个 `vehicle_data` 查询端点及单元测试）
- `deploy/openwrt/`：OpenWrt 节点服务脚本与环境变量模板（**不含任何私钥或车架号**）
  - `etc/init.d/tesla-ble-proxy`：procd 自启服务（`S99` 启动、`K5` 先于蓝牙停止）
  - `etc/tesla-ble/env`：代理参数配置（`PROXY_PORT=8099`、`connectionTimeout=30`、`releaseAdapterWhenIdle=true` 等）
  - `usr/local/bin/tesla-ble-proxy-run`：启动包装脚本（等待 `tailscale0` 就绪后仅绑定 Tailscale IP）
  - `usr/local/bin/tesla-pair`：命令行配对快捷脚本（动态计算 BLE Beacon 并向本机代理发 `send_key`）
- `scripts/build-and-deploy.sh`：一键单元测试、交叉编译 `linux/arm64` 并原子替换部署到目标 OpenWrt 节点
- `scripts/.deploy.env.example`：目标节点配置模板（复制为 `scripts/.deploy.env` 使用，已列入 `.gitignore`）

## OpenWrt 节点运行路径

- 二进制：`/usr/local/bin/TeslaBleHttpProxy`（可选搭配 `/usr/local/bin/tesla-control`）
- 密钥目录（仅存节点本地）：`/etc/tesla-ble/key/owner/{private.pem,public.pem}`、`/etc/tesla-ble/key/active_key.json`
- 服务控制：`/etc/init.d/tesla-ble-proxy {start|stop|restart}`
- 控制台：`http://<openwrt-tailscale-ip>:8099/dashboard`
- 状态查询：`http://<openwrt-tailscale-ip>:8099/api/proxy/1/status`

## 编译与发布

```bash
# 仅跑单测 + 交叉编译到 ./build/TeslaBleHttpProxy
./scripts/build-and-deploy.sh --build-only

# 跑单测 + 编译 + 部署到目标 OpenWrt 节点
cp scripts/.deploy.env.example scripts/.deploy.env
# 编辑 scripts/.deploy.env 填写 TARGET_HOST 后执行：
./scripts/build-and-deploy.sh
```

如需单独编译特斯拉官方 `tesla-control` CLI（[teslamotors/vehicle-command](https://github.com/teslamotors/vehicle-command)）：

```bash
git clone --depth 1 https://github.com/teslamotors/vehicle-command.git
cd vehicle-command
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../build/tesla-control ./cmd/tesla-control
```

## 相对上游的主要扩展（`TeslaBleHttpProxy`）

- `internal/tesla/commands/extra_commands.go`：新增 41 个 BLE 原生指令（车窗透气/关窗、座椅加热/通风、方向盘加热、自动座椅温控、空调保持/宠物/露营、生化模式、最大除霜、过热保护、保持附件常电、低功耗模式、远程启动、驾驶 PIN、代客/访客/家长控制、媒体与音量、软件升级、显式开关尾门、`ping`、`list_keys`、`remove_key`）及 8 个新增 `vehicle_data` 端点序列化
- `internal/tesla/commands/extra_commands_test.go`：新增全套指令解析校验与执行单元测试
- `internal/tesla/commands/command.go` & `commands.go`：扩展 `Vehicle` 接口、注册新增指令与查询端点
- `internal/api/handlers/tesla.go`：`list_keys` / `remove_key` 走纯 VCSEC 域不唤醒车机，`?endpoints=` 同时支持 `,` 和 `;` 分隔
- `internal/ble/fakecar/fakecar.go`：补全模拟车测试桩方法
- `README.md`：同步完整指令与端点文档

## License

`TeslaBleHttpProxy/` 沿用上游 [wimaha/TeslaBleHttpProxy](https://github.com/wimaha/TeslaBleHttpProxy) 原开源协议（详见 `TeslaBleHttpProxy/LICENSE`）。
