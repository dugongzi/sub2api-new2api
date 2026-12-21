# 自定义模型与媒体工坊

本文说明管理员如何声明模型能力，以及用户媒体工坊如何消费这些能力。两者共享模型名称和能力概念，但自定义配置不是账号凭据、模型价格或网关可用性的替代物。

## 自定义模型配置

管理员页面为 `/admin/custom-model-config`，后端路由为 `/api/v1/admin/custom-model-configs`。配置可以使用完整模型名精确匹配，或使用前缀匹配；运行时先使用精确匹配，再使用最长匹配前缀。能力值包括已实现的图片、视频和音频等标识，视频还可指定对应 API 类型。

请求模板单独管理 `name`、描述、`request_adapter` 和 `attributes`，模型配置通过 `template_id` 关联。模板适配器只在支持的网关/媒体调用位置消费；保存模板不会自动让任意上游支持该协议。`request_adapter.match.mode` 可选 `exact`（默认）或 `prefix`：前缀模式下请求路径命中前缀后，剩余部分会自动拼接到渲染后的 `upstream.path` 之后。

`attributes` 按模态（`image` / `video` / `audio`）声明字段，每个模态块为 `{"mode": "overlay|replace", "fields": [...]}`。`mode` 只影响媒体工坊参数面板的渲染方式，不参与请求适配和计费：

| 情况 | 媒体工坊参数面板 |
| --- | --- |
| 未配置模板，或该模态 `fields` 为空 | 渲染内置参数，与未引入属性配置时一致 |
| `replace` | 只渲染模板声明的字段，内置参数控件全部隐藏 |
| `overlay`（默认） | 内置参数照常渲染，模板中同名字段替换对应控件 |

`overlay` 的同名映射为 `size`、`quality`、`n`（图片）与 `resolution`、`aspect_ratio`、`duration`（视频）；被替换的内置参数不再随请求发送。字段级 `ui: hidden` 由前端隐藏，后端仍按声明校验提交值。归一化、校验和错误码（`MODEL_ATTRIBUTES_INVALID`、`MODEL_ATTRIBUTE_REQUIRED`、`MODEL_ATTRIBUTE_INVALID`）由 `backend/internal/application/service/model_attributes.go` 负责。

`custom_model_config_enabled` 是运行时总开关。关闭时保留管理端配置，但网关运行时不使用它。管理端的 `runtime=1` 查询只返回当前启用的运行时配置，供媒体能力缓存按需加载。后端运行时缓存约 5 秒刷新；前端能力判定缓存 60 秒并合并并发刷新请求，保存或删除后应主动失效。

## 媒体工坊

用户页面为 `/media-studio`，由 `media_studio_enabled` 控制。用户端先读取媒体配置和模型列表，再创建会话；图片可以同步返回或转入异步任务，视频提交任务后轮询状态并通过 API Key 读取受保护内容。批量图片是独立页面 `/batch-image`，当前未内嵌在媒体工坊中，详见 [批量图片](BATCH_IMAGE_MVP.md)。

管理员可以在分组编辑器中启用“可用模型”并选择模型。设置保存在 `groups.model_allowlist`，同时过滤模型列表、Codex manifest、Gemini/Antigravity 列表和批量生图列表，并在网关请求进入合成路由与调度前校验客户端模型名；未启用时保持账号能力发现和旧 `models_list_config` 展示配置兼容。

媒体工坊支持的模型来自后端分组、账号能力和自定义能力解析。配置模型能力只影响能力筛选和请求适配，不创建账号、不绕过 API Key/分组权限，也不改变计费。会话接口通过作用于 `/v1` 的 HttpOnly Cookie 设置托管凭据，响应体不包含密钥。工坊发起网关请求时同时发送 `X-Media-Studio-Session: 1`。本地存储保存分组、模型、生成参数和包含提示词的会话记录，图片、视频与参考素材存放在按用户隔离的 IndexedDB。服务器不提供会话或作品库归档接口，也不为历史作品新增对象存储写入。异步图片生成不属于本次同步范围，继续沿用主线实现。

媒体工坊自动发现当前用户可用的分组，按模型能力分别列出图片、视频、音频和对话选项。同一分组可以出现在多种模式下。管理员通过分组权限、模型列表和能力配置控制可见范围。用户看不到某个模型时，先核对该用户能否使用所属分组，再检查模型白名单和能力配置。

旧管理接口 `/api/v1/admin/media-studio/group-routes` 保留历史配置的读写兼容性。修改该接口中的记录不会改变用户端的可用分组。分组管理页已移除手动绑定和对应标签。

### 对话附件

在输入框选择、粘贴或拖入文件。可以只发送附件，也可以添加文字和图片。发送前可在草稿中预览提取的文字。

| 文件 | 发送给模型的内容 |
| --- | --- |
| 图片 | 作为 `image_url` 发送，需模型具备视觉能力 |
| PDF | 通过 `file` 发送原文件，所选模型与转发通道都需支持 PDF |
| DOCX、PPTX | 浏览器提取正文或幻灯片文字，嵌入图片和排版不会保留 |
| XLS、XLSX | 可见工作表的名称与 CSV 数据 |
| 文本、代码、CSV 等 | 文件名及正文，支持 UTF-8 和带 BOM 的 UTF-16 |

每轮图片和文档合计最多 9 个、80 MiB，每个文件最多 20 MiB。文本源文件最多 1 MiB。文本和 Office 提取结果每轮合计最多 10 万个字符。若模型禁用上传或限制更低，以模型配置为准。遇到加密或复杂的 Office 文件时，可以先导出为纯文本再发送。

多轮上下文最多包含最近 20 条历史消息。图片和 PDF 共用 80 MiB 的请求预算，文档正文每次请求最多 20 万个字符。当前轮和最近的完整附件优先保留，历史内容再次发送会产生用量。已发送的 PDF 和提取文字按用户缓存在当前浏览器的 IndexedDB 中，清理浏览器数据后可能需要重新添加附件。

## 失败与安全边界

异步图片/视频的“已受理”不等于生成完成，页面必须轮询终态并处理失败、取消和超时。受保护媒体读取必须走认证请求或受控签名 URL，不能把 access token 拼进资源地址。模型列表中的未知能力应回退到本地化未知状态，不能拼接未经验证的翻译 key。

能力缓存不可在应用启动时为匿名用户强制请求管理员接口；它应在实际媒体或管理场景按需加载。请求模板和媒体配置的 JSON 大小、字段和 URL 校验由后端 handler/service 执行，前端校验只用于交互反馈。

Responses 编辑图片的 `input_image.image_url` 和 `input_image_mask.image_url` 只下载公开 HTTP(S) 地址；是否接受 HTTP 继续遵循 `security.url_allowlist.allow_insecure_http`。私网、回环、链路本地、元数据及共享地址始终拒绝，管理员配置的 `allow_private_hosts` 不适用于这些用户输入。下载器校验全部 DNS 结果、固定连接 IP，并对重定向逐跳校验；保留本地 `/generated/`、base64 data URL 和账号 `file_id` 输入。每次远程下载总超时为 30 秒，原有大小上限继续生效。HTTP/HTTPS 代理需要允许对目标图片端口建立 CONNECT 隧道；SOCKS 代理使用固定 IP。验证及影响说明见 [安全修复记录](SECURITY_REVIEW_RESPONSES_IMAGE_SSRF_20261006.md)。

## 事实源与验证

- 前端 owner：[custom-model-config](../frontend/src/features/custom-model-config/README.md) 与 [media-studio](../frontend/src/features/media-studio/README.md)。
- 后端入口：`backend/internal/transport/http/handler/admin/custom_model_config_handler.go`、`media_studio_handler.go` 与对应 application service。
- 异步图片接口：[异步图片任务](ASYNC_IMAGE_TASKS.md)；通用模型、账号和计费链路：[关键请求链路](REQUEST_LIFECYCLES.md)。

从仓库根目录执行：

```sh
cd backend && go test ./internal/application/service -run 'TestCustomModel|TestMediaStudio'
cd backend && go test ./internal/transport/http/handler/admin -run 'TestCustomModel'
cd frontend && pnpm exec vitest run src/features/custom-model-config src/features/media-studio
```

新增能力、模板字段或媒体模式时，同时更新 DTO、管理端设置、用户模型列表、错误处理、计费和流式/异步测试。

## 多模态账号与火山方舟

[生图与视频 API 调用指南](MEDIA_API.md)提供从模型查询到下载结果的命令示例。

管理 API 中为 multimodal 分组的 API Key 账号设置 `credentials.media_protocol` 为 `ark`，同时配置上游地址、密钥、模型映射和价格。未设置时保持 relay。支持文生图、参考图编辑、文生视频及首帧图生视频。

### 方舟原生任务协议

Ark SDK 的 Base URL 填写网关地址加 `/api/v3`。在 `/api/v3/contents/generations/tasks` 上用 POST 创建任务，GET 查询和 DELETE 取消时在路径后追加创建响应中的完整网关 ID。前缀也可用 `/v3`、`/v1` 或省略。多模态分组按本节处理，OpenAI 和复合分组仍走本地 Seedance 链路。

提交 `model` 和包含 1 至 16 项的 `content` 数组。至少提供一项非空 `text`，所有文本合并后送审。图片支持首帧、尾帧和参考图，参考视频与参考音频使用 HTTPS 地址。通过顶层 `duration` 和 `resolution` 指定计价参数，可选 `ratio`、`seed`、`camera_fixed`、`watermark`、`generate_audio`、`return_last_frame`。不接受文本中的时长或分辨率指令，也不接受 `frames`、`callback_url`、`service_tier` 和 `execution_expires_after`。

查询、取片和取消都校验原用户、API Key、分组与账号。已冻结全部可用余额时仍可查询或取消已有任务。新建任务仍需通过正常准入。只有成功结算后才会交付带签名的下载地址。

| 删除时的任务状态 | 网关处理 |
| --- | --- |
| 排队中 | 上游确认取消后释放冻结 |
| 运行中 | 返回 HTTP 409，保留冻结 |
| 成功 | 先结算再删除，结算失败时保留任务 |
| 失败、过期或已取消 | 先释放冻结再删除 |

### 视频价格与冻结

按输出 token 收费时，在渠道中为视频模型显式配置 token 计费和输出单价。冻结量按分辨率档位的最大像素面积乘以 24 帧每秒和时长，除以 1024，增加 10% 余量并向上取整。结算时按方舟返回的 `completion_tokens` 与预估量之比折算，最高扣除原冻结额。上游未报告有效用量时按原冻结额结算。按次计费仍使用请求的分辨率档位，时长变化不影响单次费用。
