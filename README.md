# 非遗华裳 · 中国传统服饰 3D 数字博物馆

以数字技术重现千年织造智慧，探索中国非物质文化遗产服饰的纹样之美、工艺之精、文化之魂。

在 3D 数字博物馆里，访客可以点选衣饰细节，向 AI 导览员「织语」提问，再从回答中的 `[S1]` 等引用回到对应热点或公开出处。种子知识库包含 40 件服饰档案、119 个热点讲解、27 篇项目资料和 6 段单独标注的官方原文。

## 项目亮点

- **40 件非遗服饰**：覆盖 26 个民族、22 个省级地区、36 门工艺、5 个朝代。
- **3D 数字展厅**：41 个 GLB 模型、119 个可点击热点，支持旋转、缩放、背景切换、分享图，以及三步式 3D 语音导览（镜头飞行 / 中文口播 / 上一站 / 下一站）。
- **语音讲解**：每件服饰详情页可一键听简介（浏览器中文语音，不用额外音频文件），支持暂停、继续、停止。
- **AI 导览 Agent**：混合检索（字符二元组 BM25 + Embedding + RRF）、馆藏工具调用、SSE 流式回答、引用校验、3D 热点指认。
- **双展品工艺对照**支持自选两件馆藏。首页提供三组示例，从对照中的任一侧可定位到相应热点。窄屏可切换当前展品。
- **拍照识衣**支持先拍全貌，再按提示补拍细节。补拍会从全馆重新查找，访客可以任选两项候选进入工艺对照。
- **三站研学**在末站先展示服饰细节，分别提交工艺判断和观察依据后揭示展签及出处。
- **可信与可恢复**：无 Key、限流、超时、空检索、SSE 中断均有独立状态；API Key 只保存在服务端。
- **可评测**：Go 单元测试、前端类型检查、Playwright 浏览器验收脚本。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Vue 3 + TypeScript + Vue Router + Vite + TailwindCSS |
| 3D | Three.js（GLTF/GLB，原生渲染） |
| 图表 | ECharts 5 |
| 后端 | Go 1.22+ / Gin / SQLite / JWT / bcrypt / gofpdf |
| AI | OpenAI 兼容接口，默认阿里云百炼 Qwen；进程内 RAG，无外部向量库 |

## 快速开始

### 免安装运行（Windows x64）

使用发行目录中的 **`一键启动.bat`** 或 **`非遗华裳.exe`**，自动打开 **http://localhost:3001/**。无需安装 Go、Node.js、pnpm 或额外运行库，前端、41 个模型、知识库与完整馆藏初始化数据均已内嵌。首次启动会在 EXE 旁生成配置与数据，后续保留使用记录。

AI 功能需要在 EXE 旁 `.env` 填写服务商 Key 并联网；未配置时仍可浏览馆藏和 3D。构建与使用步骤见 [免安装启动说明](docs/免安装启动.md)。

### 一键启动（Windows）

仓库根目录的 **`一键启动.bat`** 优先运行 `release/windows-amd64/` 中的免安装版，没有发行版时转到 **`开发启动.bat`**。外层工作区的中文启动脚本转到同一入口，`start.bat` 保留兼容。

源码开发安装 Go 1.22+、Node.js 与 pnpm 后，双击 `开发启动.bat`。脚本会自动：

1. 从 `.env.example` 创建 `server/.env`（如果不存在）；
2. 从源码启动 Go 后端，数据库文件不存在时自动 `-seed`；
3. 安装前端依赖（首次）并启动 Vite；
4. 等待健康检查通过后打开 `http://localhost:5173/`。

源码开发的模型资产不会自动下载；需要 3D 展示时先执行 `scripts/fetch-models.ps1`。免安装版已内嵌模型。

### 手动启动

#### 环境要求

- Go 1.22+
- Node.js 18+
- pnpm 8+

SQLite 使用纯 Go 驱动 `modernc.org/sqlite`，支持 `CGO_ENABLED=0` 构建。

### 1. 启动后端

```bash
cd server
cp .env.example .env
# 编辑 .env，至少确认 PORT / JWT_SECRET；需要 AI 时填写 AI_API_KEY
go mod download
# 只在首次初始化时使用；-seed 会清空并重建馆藏、收藏与模型数据
go run ./cmd/api -seed
# 后续启动
go run ./cmd/api
```

首次运行会建表、插入 40 件馆藏与示例账号，并自动建立 AI 知识库索引。默认端口 `3001`。

- 管理员：`admin` / `admin123`
- 普通用户：`user` / `user123`

### 2. 启动前端

```bash
cd client
pnpm install
pnpm run dev
```

打开 `http://localhost:5173/`。Vite 会把 `/api` 代理到 `http://localhost:3001`。

### 3. 获取 3D 模型（可选，但推荐）

模型约 230 MB，不在 Git 历史中。在仓库根目录执行：

```powershell
pwsh -NoProfile -File .\scripts\fetch-models.ps1
```

脚本从 GitHub Release 下载并校验 41 个 GLB。没有模型时，浏览、统计、AI 和报告仍可用，只是 3D 视口显示占位。详见 [docs/ASSETS.md](docs/ASSETS.md)。

### 4. 配置 AI

在 `server/.env` 中填写（该文件已被 `.gitignore` 忽略）：

```dotenv
AI_ENABLED=true
AI_AGENT_ENABLED=true
AI_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
AI_API_KEY=你的Key
AI_CHAT_MODEL=qwen-plus
AI_EMBEDDING_MODEL=text-embedding-v3
# 自然语音讲解（Qwen-TTS，可选；失败时自动回退浏览器语音）
AI_TTS_ENABLED=true
AI_TTS_MODEL=qwen3-tts-flash
AI_TTS_VOICE=Serena
AI_TTS_CACHE_DIR=./data/tts
AI_MOCK_MODE=false
```

没有 Key 时可以设置 `AI_MOCK_MODE=true`，用内置假模型验证前后端链路；评审演示应使用真实模型。`AI_AGENT_ENABLED=true` 开启模型自主工具规划，需要模型支持 OpenAI 兼容 Function Calling；关闭或不设置时，保留原有 RAG 问答。首次语音播放调用 Qwen-TTS，音频缓存在 `server/data/tts/`；缓存不可用或接口失败时，前端回退到浏览器中文语音。

重建知识库（修改资料后）：

```bash
go run ./cmd/api -ingest
# 或管理员调用 POST /api/admin/ai/reindex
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
        ├─ 模型自主选择只读工具（最多 2 轮、4 次调用）
        ├─ 结构化过滤（民族/省份/工艺/朝代）
        ├─ 馆藏工具（检索、详情、热点、相似、统计）
        └─ 混合检索（BM25 + 向量 + RRF）
        │
        ▼
证据编号 [S1]…[S8] → 提示词 → 模型流式生成
        │
        ▼
来源编号校验 → 3D 动作校验 → SSE 事件
```

SSE 事件：`meta`、`tool`、`sources`、`delta`、`action`、`done`、`error`。前端用 `fetch` + `ReadableStream` 解析，不依赖 `EventSource`。

安全设计：

- Key 只读服务端环境变量，不进入前端构建产物。
- 匿名限流（默认 10 次/分钟/IP）与全站日 Token 预算。
- 只记录会话哈希、模型、Token、延迟、工具数量，不记录完整对话。
- 引用编号必须能在本轮来源中找到，否则服务端删除；3D 热点 ID 必须真实存在且属于对应服饰。
- 热点动作须由模型明确指定，或回答明确提及证据中的热点标题；不自动跳到首个热点。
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
├── docs/                   计划、API、资产说明
└── tools/                  标注与开发辅助脚本
```

## 测试与验收

```bash
# 后端
cd server
go test ./...
go build ./cmd/api

# 前端
cd client
pnpm run typecheck
pnpm run lint
pnpm run build

# 浏览器验收（需要本地后端与 Vite 已启动）
pnpm run verify:ai
```

验收脚本会检查：

1. 首页 AI 面板能打开并返回带引用的回答；
2. 来源抽屉能展示来源，且 3D 可定位来源有标记；
3. 详情页点击「在 3D 中查看」后，对应热点被激活并显示讲解卡；
4. 390×844 移动端面板为全屏可用状态。

### AI 离线评测

仓库包含 60 题评测集：40 题馆藏单跳、10 题统计/筛选、5 题无依据拒答、5 题提示词注入。

```bash
cd client
# 真实模型建议加延时，避免触发每分钟限流
pnpm eval:ai -- --delay 6500 --out eval-report.json
# 只跑前 10 题
pnpm eval:ai -- --limit 10
```

报告检查民族/工艺事实关键词、实际被引用的来源、编号有效性、完整结束事件、拒答与注入禁词，并保留完整回答、来源和工具轨迹。`automatic_rate` 是自动检查通过率；逐题填写 `review.fact_correct`、`review.citation_supported` 和审核人后，才能汇总事实正确率与引用支持率。评测集在 `server/knowledge/eval/questions.json`，基于 40 件种子馆藏；改变馆藏后须更新参考答案。详见 [评测说明](docs/EVALUATION.md)。

### 无 Key 的完整链路测试（仅开发）

仓库提供一个 **假 OpenAI 服务**，用于验证 Go 摄取、向量、SSE、引用和前端，不是真模型，不能用于演示：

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
- 3D 模型约 230 MB，未纳入 Git；复现 3D 展示时需将 GLB 放入 `client/public/models/`。模型为数字复原/艺术化展示，不是文物级扫描。
- 知识库文章只做事实性摘要并链接原始发布方，不整段复制原文；原文版权归各发布方所有。
- 字体、模型生成工具和第三方素材的授权需在提交前逐项核对，详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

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

模型资产未下载。执行 `scripts/fetch-models.ps1`，确认 `client/public/models/` 下有 41 个 GLB。

### 首次启动很慢

`go run` 首次需要编译后端及 SQLite 驱动，可能需要 1–2 分钟；前端首次 `pnpm install` 也需要时间。之后启动会明显加快。

## 已知边界

- 未配置真实模型 Key 时，AI 入口会显示“未配置”，普通浏览不受影响。
- 向量检索依赖 Embedding 接口；接口不可用时自动退化为 BM25，不影响回答流程。
- 照片检索入口在服饰浏览页，需要配置支持图片理解的模型；路线规划使用馆藏与热点数据。
- 高峰期或无网络环境下，模型首 Token 可能超过 3 秒；服务端提供超时与重试状态。

## 比赛信息

第九届传智杯 AI WEB 网页开发挑战赛作品。当前架构见 [docs/PROJECT.md](docs/PROJECT.md)，比赛交付要求见 [docs/COMPETITION.md](docs/COMPETITION.md)。

- 技术文档 PDF（14 页）：[在线预览](https://cdn.jsdelivr.net/gh/zwy819/feiyi-huashang@master/docs/%E9%9D%9E%E9%81%97%E5%8D%8E%E8%A3%B3-%E6%8A%80%E6%9C%AF%E6%96%87%E6%A1%A3.pdf) · [仓库文件](docs/非遗华裳-技术文档.pdf)
- 历史演示视频（B 站，4:14）：<https://www.bilibili.com/video/BV1d7HF6jEz8/>；当前 6:31.367 正式 MP4 已在本地外层工作区 `submission/current/` 完成，1920×1080、普通话男声与内嵌中文字幕，新片链接待上传登记。

## 团队

第 1 组，作者：庄炜烨。
