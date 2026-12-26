# 非遗华裳系统架构

更新于 2026 年 12 月 26 日。

非遗华裳面向服饰文化学习与浏览，把馆藏检索、带来源的 AI 问答和 3D 热点讲解连接起来。访客可以匿名浏览与提问；登录后使用收藏、报告、评论和投稿；管理员维护馆藏、模型与审核内容。

## 运行架构

```text
浏览器：Vue 3 + TypeScript
  ├─ 路由页面、AI 面板、Three.js、ECharts
  └─ /api → Vite 代理 → Go / Gin :3001
                           ├─ Handler → Service → Store
                           ├─ AI：工具规划、混合检索、SSE
                           ├─ TTS：语音缓存与浏览器语音回退
                           └─ SQLite、模型、报告与语音文件
```

前端开发端口为 5173，固定端口被占用时启动失败并提示。后端主要承担数据、鉴权与模型接入，前端承担可视化、会话状态和 3D 交互。

## 代码边界

| 目录 | 职责 |
| --- | --- |
| `client/src/pages/` | 页面取数、路由上下文与用户操作协调 |
| `client/src/pages/Compare/ComparePage.vue` | 管理左右展品、对比证据、热点定位及窄屏下的查看器切换 |
| `client/src/components/3D/ModelViewer.vue` | Three.js 场景、模型加载、相机飞行、资源释放与公开控制接口 |
| `client/src/composables/useModelHotspots.ts` | 热点投影、遮挡检测、选择状态 |
| `client/src/components/3D/TourControls.vue` | 导览控制条展示与交互事件 |
| `client/src/components/AI/` | 会话、来源抽屉、回答与工具轨迹展示 |
| `client/src/composables/useAiChat.ts` | 会话、流式状态、上下文和中断 |
| `client/src/composables/useNarration.ts` | 同一页面共享的语音播放状态，协调服务端 TTS 与浏览器语音 |
| `client/src/services/` | REST、SSE 与路线接口 |
| `server/internal/handler/` | 参数、鉴权上下文、HTTP 返回 |
| `server/internal/service/` | 认证、报告、模型、统计与拍照试衣 |
| `server/internal/model/` | 实体与参数化 SQL 数据访问 |
| `server/internal/ai/` | 知识摄取、检索、模型接入、工具执行与引用编号校验 |
| `server/mcp/` | 独立 Go 模块，复用六项馆藏工具，提供 stdio 和 Streamable HTTP 接入 |
| `server/internal/tour/` | 解析中文时间、兴趣和排除项，根据馆藏与热点安排站点 |
| `server/internal/tts/` | 语音生成和缓存 |

详情页保留导览状态、路由和语音的统一协调；模型场景负责创建与释放 Three.js 资源，热点投影模块通过 getter 读取这些对象，不把渲染器放入 Vue 深层响应式状态。

## AI 问答

1. 校验问题、历史、页面上下文、请求频率和日 Token 预算。入口先按对象、动作和语境判断请求范围。规则无法确定且含敏感线索时，再调用主模型复核当前问题，随后决定是否进入检索。
2. 明确的馆藏字段、筛选、统计可直接查库。开启检索后，首页或图录上的独立工艺首问可跳过规划，直接检索与选句。分流要求没有历史，也没有展品、热点、对照、相机或路线上下文。查展品、定位、排行和安排行程仍走常规路径。
3. 启用 `AI_AGENT_ENABLED` 时，主模型可通过 Function Calling 选择只读工具，每次请求最多规划 2 轮、执行 4 次。检索或相似推荐返回空列表时，结果仅供规划器决定下一步，不占用选句证据名额。
4. BM25 与向量检索分别排名，经 RRF 融合，再与档案、热点和工具结果合并去重，保留最多 8 项。独立工艺题若要求提供资料出处，优先采用项目整理和官方原文。开启 `AI_EVIDENCE_TRACE` 可查看召回顺序、合并顺序和实际保留数量。
5. 服务端将证据拆成带编号的原句，证据区上限 9,000 字符。独立比较题会提示多篇资料共有的双字词和对应编号。“怎样处理布料”按工序选句，另问材质时再查用料。数字复原问题分别查找制作依据、精度和使用限制。模型最多选择六句，服务端核对编号、去重并按显示顺序标注 `[S1]`、`[S2]` 等。
6. 前端通过 SSE 接收来源、正文、工具状态和定位动作。点击引文时，页面按展品与热点 ID 选择查看器，聚焦目标位置。

`AI_CHAT_MODEL` 用于工具规划、常规问答与研学诊断。独立工艺题可用 `AI_KNOWLEDGE_MODEL` 指定选句模型，留空沿用主模型。`/api/ai/status` 返回模型与检索配置。SSE 的 `meta` 含 `model`、`knowledge_only` 和 `message_id`。用量表为非空回复 ID 建唯一索引，旧记录允许为空。首次反馈按回复 ID 查回对应模型，重复提交保留首次结果。

### 入口复核与用量

在 `scope_review.go` 中，主模型只读当前问题，最多输出 16 Token，时限为 5 秒。A 表示继续处理。B、C 分别表示索取非公开信息和代行管理写入，D 为编造史料，E 为缺少依据的鉴定或估价，F 为无依据的精确断代。B 到 F 由服务端直接给出对应答复。复核超时或返回无效标签时，SSE 发出可重试错误 `50201`。

查单次完整消耗时，用 `meta.message_id` 找到 `ai_usage` 的 `chat` 行，再按 `scope:` 加该 ID 查 `scope-review` 行。两项都计入每日额度。`done.usage` 只统计主回答，因此语义复核后拒答也可能显示零 Token。

### MCP 接入

网页和 MCP 服务共用 `AgentTools()` 的六项定义。外部客户端通过 `tools/list` 发现 `search_garments`、`get_garment_detail`、`get_annotations`、`find_similar`、`get_statistics` 与 `plan_tour`。`tools/call` 经 `CallCatalogTool` 复用网页的工具执行逻辑。独立会话可以用 `mode=start` 预览路线，已有行程的调整由持有进度的网页发起。

先初始化馆藏库。用 Go 1.25 或更高版本从仓库根目录运行以下命令。

```powershell
Set-Location server/mcp
go run . -transport streamable-http
```

客户端连接 `http://127.0.0.1:8765/mcp`。默认以 `mode=ro` 打开 `../data/nonlegacy.db`，可用 `-db` 指向其他已初始化的库。省略传输参数时由客户端通过 stdio 启动，工具发现与调用日志写入标准错误流。追加 `-time` 时通过 `uvx` 启动时间服务，只转发 `get_current_time`，时区固定为 `Asia/Shanghai`。[双通道调用记录](evaluations/2026-12-26/mcp.json)

### 双展品对照与追问

`/api/ai/compare` 按左右展品顺序组织证据。对纹样、部位等问题，模型选择维度和两侧热点编号，服务端按展品归属取回讲解原句。对用料问题，服务端直接读取材质字段。页面根据证据类型提供「查看 3D 热点出处」或「查看馆藏档案」。

`/api/ai/chat` 通过 `context.comparison` 接收有序展品、所选热点和比较维度。服务端逐侧核对热点归属，比较类追问若只引用到一侧，会标出缺少依据的另一侧。对话历史按展品组合区分。编辑对照问题或更换展品会取消旧请求并清空旧证据。

### 路线规划

服饰浏览页向 `/api/tour/plan` 提交自然语言，支持“十分钟”“一刻钟”“一个半小时”、指定站数以及兴趣和排除项。编辑条件会清除旧预览。对话通过 `plan_tour` 请求新路线或调整，使用 `tour_plan` 事件显示预览。Mock 模式使用本地解析器和同一套规划器。

明确要求调整行程时，若首轮只查到展品，服务端在剩余轮次内提醒模型调用 `plan_tour`。Go 从本轮问题提取可用时长，以上一版路线的剩余预算为上限。例如首站已用 6 分钟、预算还剩 24 分钟，用户说“只剩十分钟”，调整就按 10 分钟安排。每站至少 4 分钟，排除已完成的展品。访客确认后才替换后续站点。[路线调整实测](evaluations/2026-12-26/tour-adjustments.json)

### 向量索引

从当前种子数据建库得到 192 个知识块，包括 40 件服饰档案、119 个热点讲解、27 篇项目资料和 6 段官方原文。原文与项目摘要分别入库，来源卡显示各自类型，官方原文保留发布机构与原始链接。

文档内容或 Embedding 模型变化、向量缺失时，摄取流程重新生成相应分块与向量。查询只比较同模型、同维度的向量；向量接口失败时使用 BM25。`-ingest` 和管理员重建接口强制刷新知识库，不重置馆藏。

### 统计含义

`total` 计算服饰总数或非空字段的不同类别数，支持民族、省份、工艺和朝代过滤。`ranking` 返回按件数排序的前 8 个分类。AI 统计按完整字段分组，“蜡染+刺绣”计作一种组合，共 36 种。工艺分布图按加号拆分，分别统计 34 项工艺。

## 3D 与语音

模型优先通过 `/api/models/:id/file` 读取，兼容 `model_url`。模型查看器支持旋转、缩放、热点、背景切换、镜头飞行和分享截图。对比页在窄屏首次选择右侧时加载第二个模型，之后复用两侧画布和视角。画布离屏时暂停绘制。导览控制条与详情页共用语音状态。

Qwen-TTS 音频缓存在 `server/data/tts/`，失败时回退到浏览器中文语音。热点投影复用 Vector3 和 Raycaster。常规网格通过 BVH 加速遮挡射线的首次命中检测，蒙皮或变形网格沿用各自的相交算法。遮挡或视口外的点位隐藏。

### 图像与语音输入

识衣照片在浏览器端重新编码，移除 EXIF 元数据并将长边限制在 1,600 像素以内。访客确认后，视觉模型提取可见特征与推测属性。馆藏不超过 60 件时，服务端提供完整图录，含编号、名称、材质、纹样和热点标题。模型用 `catalog_ids` 按相似度提名至多三件，空数组表示没有匹配。超过 60 件时走全馆属性检索，旧版属性缺少该字段时也沿用这一路径。

Go 只给库内候选计分，按提名顺序加 3、2、1 分，再结合形制、字段与热点匹配排序。当前 40 件中仅匹配 1–8 件的双字词按匹配件数的倒数加分，累计上限 3 分。补拍时浏览器回传首图属性。模型只收到首图可见观察、补拍照片和全馆图录，Go 合并两次提名并为新命中的局部细节各加 2.5 分。服务端最多返回五件，页面展示前三件。即使首图无匹配，访客也可补拍，并将两张图的观察带入详情页追问。

拍照试衣在详情页发起，界面在生成前提示照片会发往百炼。服务端按展品 ID 读取参考图，依次提交人像与服饰两张图给 `AI_TRY_ON_MODEL`。浏览器接收标为 `no-store` 的 PNG，可下载结果。

问答面板将录音转为 16 kHz 单声道 PCM WAV，转写结果先写入可编辑草稿。默认 `qwen3-asr-flash` 在兼容接口的 system 文本数组中接收术语。选用 `AI_ASR_MODEL=qwen-audio-3.1-asr-flash` 且服务地址以 `/compatible-mode/v1` 结尾时，转写使用同一工作空间的百炼原生接口，按 `input_text`、`input_audio` 顺序提交词表和音频。访客确认提问后，路线工具和图录规划入口共用时长解析，均将“只剩10min”识别为 10 分钟。[真人朗读、配音和浏览器对照](EVALUATION.md#真人朗读与合成配音的转写对照)

## 启动与数据

Windows 免安装发行版将 Vue 生产页面、模型、知识库、馆藏初始化数据与 Go 服务打成一个 EXE，使用 `CGO_ENABLED=0`，直接在本机 3001 端口提供页面和 API。双击中文 `一键启动.bat` 或 EXE，无需 Go、Node.js 或 pnpm。运行数据和可编辑配置释放到 EXE 旁，首次建立 40 件馆藏、40 条模型关联与 119 个热点。见 [免安装启动](免安装启动.md)。

源码开发可沿用 CI 的 Go 1.23、Node.js 22 与 pnpm 11.9。SQLite 使用纯 Go 驱动 `modernc.org/sqlite`，保留 WAL 和外键约束。`开发启动.bat` 以 `CGO_ENABLED=0` 启动 Go 服务与 Vite，并等待健康检查。仓库和外层的 `一键启动.bat` 优先发行版，缺少发行版时转入源码开发。`start.bat` 是兼容入口。

源码版和免安装版共用 `server/seed/catalog.json`。源码版启动时按名称、描述和文件名核对种子馆藏，补齐空缺的模型关联并逐件记录处理状态。保留已有用户收藏、管理员替换的模型及后续主动移除的关联。

首次运行按 [README](../README.md) 获取模型、配置环境并用 `-seed` 初始化空库。已有数据库在仓库根目录分别打开两个终端启动。

```powershell
Set-Location server
go run ./cmd/api

# 另开终端
Set-Location client
pnpm install --frozen-lockfile
pnpm run dev
```

`-seed` 会重建馆藏、收藏、模型数据与模型目录，适用于首次初始化或明确重置。

数据库在 `server/data/nonlegacy.db`，上传模型在 `server/data/models/`，模型源文件在 `client/public/models/`，报告在 `server/reports/`。本地配置、数据库、模型原件、缓存和构建产物不进入 Git；资产获取见 [ASSETS.md](ASSETS.md)。

## 验证入口

```powershell
# server/，与 CI 一样关闭 CGO
$env:CGO_ENABLED = "0"
go test ./...
go build ./cmd/api

# client/
pnpm run lint
pnpm run typecheck
pnpm run build
pnpm verify:ai
pnpm verify:tour
pnpm eval:vision --check-only --manifest ../docs/vision-clear-manifest.json
```

CI 执行 Go 测试与编译、前端 lint、类型检查和构建。独立 MCP 模块需另在 `server/mcp/` 运行 `go test ./...`。浏览器验收需要运行中的前后端。60 道基础题检查馆藏查询、统计与拒答。工艺问答用 100 道固定题与 24 道追加题检查事实和出处。另用 12 组同义问法，每组两问、各跑两轮，检验换一种说法后能否答全。各轮配置和结果见 [AI 导览评测](EVALUATION.md) 与 [交互验收记录](NATIONAL-VERIFICATION.md)。
