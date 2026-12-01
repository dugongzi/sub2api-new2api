# Seedance 原生 API

Sub2API 支持火山方舟 Ark 的异步视频任务协议，不把 `content[]` 转换成 OpenAI `messages` 或 Grok `prompt`。

## 配置

1. 创建 OpenAI 平台的 **API Key** 账号，填写 Ark API Key；Base URL 使用 `https://ark.cn-beijing.volces.com/api/v3`，兼容服务可填写自己的 `/api/v3` 或 `/v3` Base URL。
2. 在账号端点能力中显式勾选 **Seedance (Ark)**。默认不启用，避免请求误调度到其他 OpenAI 账号。创建、编辑与批量编辑均支持该设置。
3. 将账号加入 OpenAI 分组，并确保分组允许视频生成；合成分组也可路由到这些账号。
4. 配置模型映射，例如将公开模型名映射到 `doubao-seedance-*` 模型或 `ep-*` 推理接入点，并为实际计费模型配置输出 token 价格。本接口不使用 Grok 的按秒视频价格。

## 调用

```bash
curl "$SUB2API_BASE_URL/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $SUB2API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "seedance-video",
    "content": [{"type": "text", "text": "海浪轻轻拍打沙滩"}],
    "duration": 5,
    "resolution": "720p",
    "ratio": "16:9",
    "generate_audio": true
  }'

# 使用创建响应中的原生 id 查询，直至 succeeded / failed / cancelled 等终态。
curl "$SUB2API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $SUB2API_KEY"

curl -X DELETE "$SUB2API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $SUB2API_KEY"
```

亦支持 `/v3`、`/v1` 和无版本前缀别名。Ark SDK 的 Base URL 可设置为 `$SUB2API_BASE_URL/api/v3`。文本、图片、视频、音频内容、角色及扩展参数原样传递，仅按账号配置改写模型名；响应保持上游原生格式。

## 任务与计费

- 查询和删除只能访问同一用户、同一 API Key、同一分组创建的任务，并始终使用原提交账号，不会转到其他账号。
- 普通余额分组启用持久化预留时，提交前按预计 token 金额冻结余额，创建成功后将预留绑定到任务、用户、API Key、分组及提交账号。余额已全部冻结的任务所有者仍可轮询。
- 首次查询到 `succeeded` 且上游提供正数 `usage.completion_tokens` 时，按创建时的模型和实际输出 token 结算。持久化预留的扣款与用量日志在同一事务提交，重复轮询只结算一次。轮询到 `failed`、`cancelled` 或 `expired` 时释放预留。
- 订阅及旧任务通过 Redis 的待结算快照与认领标志防止重复计费。读取或认领快照发生错误时，客户端可重试查询。若已确认快照缺失，系统不估算费用，有持久化预留的任务会释放预留。
- Redis 待结算快照默认保留 24 小时，客户端应在有效期内轮询。
- 不开放上游任务列表接口，防止共享账号的任务泄露给其他用户。删除遵循上游语义，不自动退款。
- 异步创建的上游错误不自动重试，以免重复创建付费任务。
