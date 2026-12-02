# F5 本地签名插件验收

从仓库根目录执行以下 PowerShell 命令。`out/` 中的包和公钥适用于同一轮验收。当前提供 linux/amd64 包，重建时将 `--platform` 设为后端容器的架构。构建器只复制模块清单、公开插件 SDK 和本目录的两个 Go 文件。

```powershell
$d = (Resolve-Path .bin/p7-handoff/evidence/task8-plugin).Path
docker buildx build --platform linux/amd64 --build-context sdk=./backend --output "type=local,dest=$d/out" -f "$d/Dockerfile" "$d"
Get-Content -LiteralPath "$d/out/publisher.pub"
```

将这次生成的公钥合并到一次性后端的有效 `config.yaml`，随该配置启动或重启服务。发布者私钥仅在打包进程内生成和使用。

```yaml
plugins:
  allow_unsigned: false
  trusted_publishers:
    task8-local: "<out/publisher.pub 的单行内容>"
```

在任务 8 的隔离网络和数据库内，使用正常管理流程准备一个可调度的合成 OpenAI OAuth 账号和只路由到该账号的测试分组，选择该组支持的模型。应用仅连接本地测试依赖。通过正常登录与当前环境要求的 step-up 获得一次性管理员会话。执行命令前，在当前进程环境中设置以下值。

| 变量 | 值 |
|---|---|
| `TASK8_APP_CONTAINER` | 已运行的任务 8 后端容器名或 ID |
| `TASK8_ADMIN_JWT` | 已授权本次敏感操作的合成管理员会话 access token |
| `TASK8_GATEWAY_KEY` | 绑定上述专用测试分组的本地网关密钥 |
| `TASK8_ACCOUNT_ID` | 该合成账号的正整数 ID |
| `TASK8_MODEL` | 测试分组允许通过 `/v1/responses` 请求的模型名 |
| `APP_PORT` | 容器内 HTTP 端口，默认 8080 |

```powershell
$d = (Resolve-Path .bin/p7-handoff/evidence/task8-plugin).Path
docker run --rm --network "container:$env:TASK8_APP_CONTAINER" --mount "type=bind,source=$d,target=/fixture,readonly" -e TASK8_ADMIN_JWT -e TASK8_GATEWAY_KEY -e TASK8_ACCOUNT_ID -e TASK8_MODEL -e APP_PORT python:3.13-alpine python -B /fixture/smoke.py
```

脚本通过管理员 HTTP 接口依次上传、检查签名、启用到 100% 并读取运行健康状态，然后用网关密钥发送一次真实 `/v1/responses` 流式请求。`accept_untested` 仅确认清单未列出当前宿主版本；宿主照常验签并执行管理员鉴权。插件消费协议帧，仅将合成账号 ID 和自己的固定标识送到 `127.0.0.1:18793`。同网络命名空间内的 mock 校验这两项后生成随机标记，脚本核对客户端收到的 delta 和完成事件，并确认 mock 恰好收到一次请求。

上传成功后，脚本在退出前停用、卸载本轮插件并从管理列表验证清理结果。请让该验收独占一次性应用的插件管理和回环端口 18793。若执行中外部终止，可用原管理员会话在插件管理页面清理 `local.task8.marker` 后重跑。成功时标准输出含 `result=PASS`、`mock_calls=1`、`cleanup=uninstalled` 对应的 JSON 字段。保存该行即可作为本轮证据。

## 从空库执行

从仓库根目录构建当前提交的 Linux 后端，设置 `$binary` 为本地 ELF 的绝对路径。测试使用本地 Docker 镜像、Python 3（含 cryptography）和 Node.js。Compose 使用内部网络和一次性数据库。

```powershell
$run = '.bin/p7-handoff/evidence/task8-runtime/run.ps1'
& $run Validate -BinaryPath $binary
try {
    & $run Start -BinaryPath $binary
    & $run Check
} finally {
    & $run Down
}
```

`Start` 打印二进制及容器 PID 1 的 SHA-256。`Check` 验证插件传输、推荐邀请和额度自动重置。`6a2b838fb` 的三条链路均在新库通过，实际输出见相邻 `task8-runtime/check-result.json`。
