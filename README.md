# 非遗华裳 · 非遗服饰 AI 导览与 3D 数字博物馆

同样是蓝白花纹，蜡染的冰裂纹和扎染的晕纹有什么不同？选择「蜡染与扎染的纹路」，可以在布依族蜡染裙与白族扎染上衣上分别定位两处纹样，再追问两件衣服的用料。

在 3D 数字博物馆里，访客可以点选衣饰细节，向 AI 导览员「织语」提问，再从回答中的 `[S1]` 等引用回到对应热点或公开出处。种子知识库包含 40 件服饰档案、119 个热点讲解、27 篇项目资料和 6 段单独标注的官方原文。

## 项目亮点

- **40 件非遗服饰**覆盖 26 个民族、22 个省级地区和 5 种年代标记。36 种工艺组合按单项拆分后共 34 项。
- **3D 数字展厅**为每件馆藏关联一个模型，提供 119 个热点，支持旋转、缩放、背景切换、语音导览和分享图。
- **语音讲解**支持简介与热点切换、暂停和继续。服务端缓存合成音频，浏览器也可朗读中文讲解。
- **AI 导览 Agent**可调用六种只读工具。独立工艺问题直接走混合检索和原句选择，用户可从引文定位 3D 热点。外部客户端通过 [MCP 服务](docs/PROJECT.md#mcp-接入)查询同一份馆藏。
- **双展品工艺对照**支持自选两件馆藏或从三组示例开始。纹样指向热点讲解，材质指向档案。追问保留左右展品和所选部位，窄屏切换时复用模型视角。
- **拍照识衣**在本地重新编码全貌与补拍照片，确认后发送。页面分开展示可见特征和模型推测，补拍后从全馆重新匹配，访客可以任选两项候选进入对照。
- **三站研学**在末站先展示服饰细节，分别提交工艺判断和观察依据后揭示展签及出处。
- **路线导览**可输入“十分钟想看蜡染”或“半小时看蜡染，排除银饰”。访客确认预览后逐站参观，途中调整时保留已完成站点。
- **拍照试衣**在详情页用获授权的人像与馆藏参考图生成可下载的 AI 试衣效果。
- **评测与验收**覆盖馆藏问答、真实模型检索对照、视觉属性离线回放与浏览器交互。见 [AI 导览评测](docs/EVALUATION.md) 和 [交互验收记录](docs/NATIONAL-VERIFICATION.md)。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Vue 3 + TypeScript + Vue Router + Vite + TailwindCSS |
| 3D | Three.js（GLTF/GLB，原生渲染） |
| 图表 | ECharts 5 |
| 后端 | Go 1.22+ / Gin / SQLite / JWT / bcrypt / gofpdf |
| AI | OpenAI 兼容接口，默认阿里云百炼 Qwen；进程内 RAG，无外部向量库 |

浏览器通过 REST 获取馆藏和学习数据，通过 SSE 接收 Go 服务返回的回答、来源和 3D 动作。Go 服务负责鉴权、查询 SQLite、检索知识库和访问模型接口。组件分工与数据流见 [系统架构](docs/PROJECT.md)。

## 快速开始

### 免安装运行（Windows x64）

使用发行目录中的 **`一键启动.bat`** 或 **`非遗华裳.exe`**，自动打开 **http://localhost:3001/**。无需安装 Go、Node.js、pnpm 或额外运行库，前端、41 个模型、知识库与完整馆藏初始化数据均已内嵌。首次启动会在 EXE 旁生成配置与数据，后续保留使用记录。

AI 功能需要在 EXE 旁 `.env` 填写服务商 Key 并联网；未配置时仍可浏览馆藏和 3D。构建与使用步骤见 [免安装启动说明](docs/免安装启动.md)。

### 一键启动（Windows）

仓库根目录的 **`一键启动.bat`** 优先运行 `release/windows-amd64/` 中的免安装版，没有发行版时转到 **`开发启动.bat`**。外层工作区的中文启动脚本转到同一入口，`start.bat` 保留兼容。

源码开发安装 Go、Node.js 与 pnpm，先按下文获取模型，再双击 `开发启动.bat`。启动脚本依次完成以下操作。

1. 首次从 `.env.example` 创建 `server/.env`。
2. 从源码启动 Go 后端，数据库文件不存在时自动 `-seed`。
3. 首次安装前端依赖并启动 Vite。
4. 等待健康检查通过后打开 `http://localhost:5173/`。

### 手动启动

#### 环境要求

- CI 环境使用 Go 1.23、Node.js 22 和 pnpm 11.9。
- 环境变量模板位于 [`server/.env.example`](server/.env.example)，依赖及锁定版本见 [`client/package.json`](client/package.json)、[`client/pnpm-lock.yaml`](client/pnpm-lock.yaml)、[`server/go.mod`](server/go.mod) 与 [`server/go.sum`](server/go.sum)。

SQLite 使用纯 Go 驱动 `modernc.org/sqlite`，支持 `CGO_ENABLED=0` 构建。

### 1. 获取 3D 模型

在仓库根目录使用 PowerShell 7 下载并校验 41 个 GLB，合计约 230 MiB。

```powershell
pwsh -NoProfile -File ./scripts/fetch-models.ps1
```

脚本把模型放入 `client/public/models/`。已有数据库可在下载后重启后端，服务会按种子清单补齐缺少的模型关联，保留收藏和已替换的模型。详见 [模型资产](docs/ASSETS.md)。

### 2. 启动后端

首次从仓库根目录进入 `server/`，创建环境配置。

```powershell
Set-Location server
Copy-Item .env.example .env
go mod download
```

在 `.env` 设置独立的 `JWT_SECRET`。使用真实模型时填写 `AI_API_KEY` 并按第 4 步配置。首次初始化空库时运行以下命令。

```powershell
go run ./cmd/api -seed
```

`-seed` 会清空并重建馆藏、收藏和模型数据，插入 40 件馆藏与示例账号，然后启动 API 服务。已有数据库日常启动使用 `go run ./cmd/api`。默认端口为 `3001`。

- 管理员：`admin` / `admin123`
- 普通用户：`user` / `user123`

### 3. 启动前端

另开终端，从仓库根目录启动前端。

```powershell
Set-Location client
pnpm install --frozen-lockfile
pnpm run dev
```

打开 `http://localhost:5173/`。Vite 会把 `/api` 代理到 `http://localhost:3001`。

### 4. 配置 AI

在 `server/.env` 中填写（该文件已被 `.gitignore` 忽略）：

```dotenv
AI_ENABLED=true
AI_AGENT_ENABLED=true
AI_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
AI_API_KEY=你的Key
AI_CHAT_MODEL=qwen-plus
AI_KNOWLEDGE_MODEL=
AI_EMBEDDING_MODEL=text-embedding-v3
# 自然语音讲解（Qwen-TTS，可选；失败时自动回退浏览器语音）
AI_TTS_ENABLED=true
AI_TTS_MODEL=qwen3-tts-flash
AI_TTS_VOICE=Serena
AI_TTS_CACHE_DIR=./data/tts
AI_MOCK_MODE=false
```

`AI_AGENT_ENABLED=true` 开启模型自主工具规划，需要支持 OpenAI 兼容 Function Calling 的模型。关闭后使用基础 RAG 问答。首页或图录上的首轮独立工艺问题可以直接检索、选句。`AI_KNOWLEDGE_MODEL` 留空时沿用主模型，也可填 `qwen4-35b-a3b` 单独切换这类请求。追问、工具规划与研学诊断使用 `AI_CHAT_MODEL`。重启后用 `/api/ai/status` 查看配置，用 SSE 的 `meta.model` 和 `meta.knowledge_only` 核对每次问答的分流结果。

设置 `AI_MOCK_MODE=true` 可使用内置模拟服务验证引用、热点与路线预览。首次语音播放调用 Qwen-TTS，音频缓存在 `server/data/tts/`，接口失败时前端回退到浏览器中文语音。

修改资料后，管理员可在线调用 `POST /api/admin/ai/reindex`。命令行方式先停止后端，再在 `server/` 重建索引并启动服务。

```bash
go run ./cmd/api -ingest
```

### 配置百炼评论审核（可选）

当 `AI_BASE_URL` 指向百炼业务空间时，评论审核会使用同一业务空间和 `AI_API_KEY`，自动生成 `decision-model` 的 System One 地址。

需要单独配置时，在 `server/.env` 中通过 `BAILIAN_MODERATION_URL` 和 `DASHSCOPE_API_KEY` 填写对应业务空间的 System One 完整地址和 API Key。 [百炼接口地址](https://help.aliyun.com/zh/model-studio/decision-model-api)

重启服务后，在管理后台的「评论审核」页查看「百炼自动审核」开关。首次使用时默认关闭，已有数据库沿用上次保存的状态。开启时，新发布和编辑的评论交由 `decision-model` 审核。模型判定合规且该选项的概率达到 95% 时自动公开，其余评论以及调用失败或超时的评论进入人工审核。

## AI 导览工作流

```text
用户问题 + 页面上下文 + 最近历史
        │
        ▼
服务端校验 / 限流 / 日预算
        │
        ├─ 明确字段和统计 → 按展品与筛选条件查询 SQLite
        ├─ 独立工艺问题 → 混合检索（BM25 + 向量 + RRF）
        └─ 展品、追问与路线 → 按需规划只读工具（最多 2 轮、4 次调用）
                             检索、详情、热点、相似、统计、路线预览
        │
        ▼
档案与统计直接答复，解释题返回选中的原句，路线先给预览
        │
        ▼
来源编号校验 → 3D 动作校验 → SSE 事件
```

前端通过 `fetch` 和 `ReadableStream` 解析 `meta`、`tool`、`sources`、`delta`、`action`、`tour_plan`、`done` 和 `error`。`tour_plan` 先展示路线预览，访客确认后写入会话进度。

### 输入校验与用量管理

- Key 只读服务端环境变量，不进入前端构建产物。
- 匿名限流（默认 10 次/分钟/IP）与全站日 Token 预算。
- 用量表记录会话哈希、回复 ID、模型、Token、延迟、工具数量和状态。反馈按 `message_id` 关联回复使用的模型，同一回复只保存首次反馈。
- 引用编号必须能在本轮来源中找到，否则服务端删除；3D 热点 ID 必须真实存在且属于对应服饰。
- 对比页按左右顺序校验展品与热点归属，按对应展品分发定位动作。
- 检索资料只作为资料处理，提示词明确抵抗资料中的注入指令。

## API 一览

所有 JSON 接口沿用 `{ "code": 0, "message": null, "data": {} }` 结构。

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/health` | 健康检查 |
| `GET` | `/api/garments` | 服饰列表（分页/筛选/搜索） |
| `GET` | `/api/garments/:id` | 服饰详情 |
| `GET` | `/api/garments/:id/annotations` | 3D 热点标注 |
| `GET` | `/api/statistics/overview` | 馆藏概览 |
| `GET` | `/api/statistics/geo` | 地理分布 |
| `POST` | `/api/report/generate` | 生成 PDF 收藏报告 |
| `GET` | `/api/ai/status` | AI 配置与知识库状态 |
| `POST` | `/api/ai/chat` | SSE 流式导览 |
| `POST` | `/api/ai/compare` | 双展品热点原句或材质档案对照 |
| `POST` | `/api/ai/vision-search` | 全貌识衣、局部补拍与全馆匹配 |
| `POST` | `/api/tour/plan` | 按中文时间、兴趣与排除项生成路线预览 |
| `POST` | `/api/ai/feedback` | 回答点赞/点踩 |
| `GET` | `/api/tts/garment/:id` | 服饰简介自然语音（WAV，缓存） |
| `GET` | `/api/tts/annotation/:id?step=1` | 3D 热点讲解语音（WAV，缓存） |
| `POST` | `/api/admin/ai/reindex` | 管理员重建知识库 |

完整接口见 [docs/API.md](docs/API.md)。

## 目录结构

```text
nonlegacy-garment-3d/
├── client/                 Vue 3 前端
│   ├── src/components/AI/  AI 面板、消息、来源抽屉、工具轨迹
│   ├── src/composables/    会话、语音与热点投影
│   ├── src/components/3D/  模型场景、导览控制条、分享图
│   ├── src/services/ai.ts  SSE 解析
│   └── scripts/            Playwright 验收脚本
├── server/                 Go 后端
│   ├── cmd/api/            入口、种子数据、AI 初始化
│   ├── internal/ai/        知识摄取、BM25、检索、工具、Provider、SSE
│   ├── internal/handler/   HTTP 处理
│   ├── knowledge/articles/ 27 篇带来源资料，其中 6 篇含独立索引的官方原文
│   └── data/nonlegacy.db   本地 SQLite（不提交）
├── docs/                   架构、API、模型清单、评测与国赛技术文档
└── tools/                  标注与开发辅助脚本
```

## 测试与验收

在仓库根目录使用 PowerShell 7 运行工程检查。

```powershell
Set-Location server
$env:CGO_ENABLED = "0"
go test ./...
go build ./cmd/api

Set-Location ../client
pnpm run typecheck
pnpm run lint
pnpm run build
```

前后端启动并启用 Mock 模式后，在 `client/` 验收交互。浏览器默认使用 Chrome，可用 `CHROME_PATH` 指定 Edge。

```powershell
pnpm run verify:ai
pnpm run verify:tour
pnpm eval:vision --check-only --manifest ../docs/vision-clear-manifest.json
```

`verify:ai` 检查首页提问、来源抽屉、热点定位与窄屏面板。`verify:tour` 检查路线创建、首站引用与调整后的进度。`eval:vision --check-only` 按当前馆藏的封面路径核对样本映射。

### AI 问答评测

在 `client/` 中运行 60 道基础题，覆盖 40 道民族与工艺题、10 道统计与筛选题、5 道无依据拒答题和 5 道提示词注入题。以下命令使用本地 Mock，连接真实模型时添加 `--allow-live`。

```powershell
pnpm eval:ai --delay 6500 --out eval-report.json
pnpm eval:ai --limit 10
```

报告检查民族/工艺事实关键词、实际被引用的来源、编号有效性、完整结束事件、拒答与注入禁词，并保留完整回答、来源和工具轨迹。`automatic_rate` 是自动检查通过率；逐题填写 `review.fact_correct`、`review.citation_supported` 和审核人后，才能汇总事实正确率与引用支持率。评测集在 `server/knowledge/eval/questions.json`，基于 40 件种子馆藏；改变馆藏后须更新参考答案。详见 [评测说明](docs/EVALUATION.md)。

工艺问答另测 [e01–e50](server/knowledge/eval/explanations.json) 和 [e51–e100](server/knowledge/eval/explanations-extra.json)，逐段核对必要事实和出处。代码冻结后又根据同一批资料编写了 [24 道新问题](server/knowledge/eval/explanations-followup.json)。`qwen-plus` 在两轮均通过的题数分别为固定题 100/100、新问法 22/24。复测命令和失败样例见 [答案级评测](docs/EVALUATION.md#检索对照)和 [30 页技术文档](docs/非遗华裳-技术文档.pdf)。

### 本地模拟模型接口

使用本地兼容接口验证 Go 摄取、向量、SSE、引用和前端。

```bash
# 终端 A
python scripts/fake-openai-server.py --port 18080

# 终端 B（使用测试数据库，避免污染正式库）
cd server
$env:PORT='3004'
$env:DB_PATH='./data/ai-test.db'
$env:AI_BASE_URL='http://localhost:18080/v1'
$env:AI_API_KEY='test'
$env:AI_MOCK_MODE='false'
go run ./cmd/api -ingest
```

然后设置 `APP_URL=http://localhost:3004` 运行 `pnpm eval:ai` 或 `pnpm verify:ai`。

## 资产与许可

- 代码以 MIT 许可发布，详见 [LICENSE](LICENSE)。
- 3D 模型用于数字复原和艺术化展示，文件清单与校验方式见 [模型资产](docs/ASSETS.md)。
- 知识库包含项目摘要和单独标注的官方摘录，记录发布机构及原文链接。
- 字体、模型生成工具和第三方素材的来源及授权信息见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

## 常见问题

### AI 状态显示“未配置”

确认 `server/.env` 中 `AI_API_KEY` 非空，并重启后端。没有 Key 时普通浏览、统计、报告仍可用，只是 AI 入口会提示未配置。

### 模型返回 401 Incorrect API key

- **百炼（DashScope）Key**：通常以 `sk-` 开头，Base URL 用 `https://dashscope.aliyuncs.com/compatible-mode/v1`。
- **百炼工作空间专用地址**：控制台可能给出 `https://ws-xxxx.cn-beijing.maas.aliyuncs.com/compatible-mode/v1` 这类带工作空间 ID 的地址。必须原样使用控制台给出的 Base URL，不能只替换通用地址，否则会返回 401。
- **QwenCloud Key**：以 `sk-ws-` 开头，必须使用创建 Key 的同一区域端点，例如新加坡：
  `https://ap-southeast-1.maas.qwencloudapi.com/compatible-mode/v1`。
- 不要把 Qwen Code 的 OAuth/登录令牌当成 API Key；请到控制台的 API Keys 页面重新创建。
- 区域不匹配、Key 复制不完整或已删除都会返回 401。修改后执行 `go run ./cmd/api -ingest` 重建向量索引。

### 3D 视口显示“暂无 3D 模型”

执行 `scripts/fetch-models.ps1`，确认 `client/public/models/` 下有 41 个 GLB，重启后端以补齐种子馆藏的模型关联。管理员主动移除的模型可在后台重新上传。

### 首次启动很慢

`go run` 首次需要编译后端及 SQLite 驱动，可能需要 1–2 分钟；前端首次 `pnpm install` 也需要时间。之后启动会明显加快。

### 图片检索与文字检索分别使用什么服务？

服饰浏览页的拍照识衣使用支持图片理解的视觉模型。文字检索将 BM25 与向量排名合并，向量接口超时时使用 BM25。浏览页的路线规划直接使用馆藏与热点数据。

## 比赛信息

第九届传智杯 AI WEB 网页开发挑战赛作品。国赛交付要求和评分对应见 [国赛交付要求](docs/COMPETITION.md)。

- [国赛技术文档 PDF](docs/非遗华裳-技术文档.pdf)

## 团队

第 1 组，作者：庄炜烨。
