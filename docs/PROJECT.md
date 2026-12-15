# 非遗华裳系统架构

更新于 2026 年 12 月 12 日。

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
| `server/internal/tour/` | 解析中文时间、兴趣和排除项，根据馆藏与热点安排站点 |
| `server/internal/tts/` | 语音生成和缓存 |

详情页保留导览状态、路由和语音的统一协调；模型场景负责创建与释放 Three.js 资源，热点投影模块通过 getter 读取这些对象，不把渲染器放入 Vue 深层响应式状态。

## AI 问答

1. 校验问题、历史、页面上下文、请求频率和日 Token 预算。
2. 对明确的馆藏字段、筛选、统计等请求直接查询数据。启用 `AI_AGENT_ENABLED` 时，模型可通过 Function Calling 选择只读工具，最多 2 轮、4 次执行。
3. 合并馆藏档案、热点与检索资料。BM25 和 Embedding 分别排序，使用 RRF 融合。去重后保留最多 8 项证据。
4. 解释与比较问题把证据拆成带编号的句子。模型选择最多六句，服务端核对编号并返回证据原句，重新编号为 `[S1]`、`[S2]` 等。
5. 前端通过 SSE 接收来源、正文、工具状态和定位动作。点击后，页面根据展品与热点 ID 选择相应查看器，聚焦目标位置。

模型可选工具为 `search_garments`、`get_garment_detail`、`get_annotations`、`find_similar`、`get_statistics` 和 `plan_tour`。服务端按馆藏和热点生成路线预览，访客确认后开始或调整参观。工具调用需要支持 OpenAI 兼容 Function Calling 的模型。

### 双展品对照与追问

`/api/ai/compare` 按左右展品顺序组织证据。对纹样、部位等问题，模型选择维度和两侧热点编号，服务端按展品归属取回讲解原句。对用料问题，服务端直接读取材质字段。页面根据证据类型提供「查看 3D 热点出处」或「查看馆藏档案」。

`/api/ai/chat` 通过 `context.comparison` 接收有序展品、所选热点和比较维度。服务端逐侧核对热点归属，比较类追问若只引用到一侧，会标出缺少依据的另一侧。对话历史按展品组合区分。编辑对照问题或更换展品会取消旧请求并清空旧证据。

### 路线规划

服饰浏览页向 `/api/tour/plan` 提交自然语言，支持“十分钟”“一刻钟”“一个半小时”、指定站数以及兴趣和排除项。编辑条件会清除旧预览。对话通过 `plan_tour` 请求新路线或调整，使用 `tour_plan` 事件显示预览。Mock 模式使用本地解析器和同一套规划器。

规划器核对馆藏和热点，排除已完成的展品，按时间、兴趣和站数限制选择站点。前端在确认后更新会话中的路线进度，保留已完成站点。

### 向量索引

从当前种子数据建库得到 192 个知识块，包括 40 件服饰档案、119 个热点讲解、27 篇项目资料和 6 段官方原文。原文与项目摘要分别入库，来源卡显示各自类型，官方原文保留发布机构与原始链接。

文档内容或 Embedding 模型变化、向量缺失时，摄取流程重新生成相应分块与向量。查询只比较同模型、同维度的向量；向量接口失败时使用 BM25。`-ingest` 和管理员重建接口强制刷新知识库，不重置馆藏。

### 统计含义

`total` 计算服饰总数或非空字段的不同类别数，支持民族、省份、工艺和朝代过滤。`ranking` 返回按件数排序的前 8 个分类。AI 统计按完整字段分组，“蜡染+刺绣”计作一种组合，共 36 种。工艺分布图按加号拆分，分别统计 34 项工艺。

## 3D 与语音

模型优先通过 `/api/models/:id/file` 读取，兼容 `model_url`。模型查看器支持旋转、缩放、热点、背景切换、镜头飞行和分享截图。对比页在窄屏首次选择右侧时加载第二个模型，之后复用两侧画布和视角。画布离屏时暂停绘制。导览控制条与详情页共用语音状态。

Qwen-TTS 音频缓存在 `server/data/tts/`，失败时回退到浏览器中文语音。热点投影复用 Vector3 和 Raycaster。常规网格通过 BVH 加速遮挡射线的首次命中检测，蒙皮或变形网格沿用各自的相交算法。遮挡或视口外的点位隐藏。

### 图像与语音输入

识衣照片在浏览器端重新编码，移除 EXIF 元数据并将长边限制在 1600 像素以内。访客确认后，视觉模型提取可见特征与推测属性。服务端用馆藏字段、形制、细节词和热点讲解匹配候选，返回最多五项，页面显示前三项。补拍后结合首次属性重新检索全馆，并将补拍观察带入追问。

拍照试衣在详情页发起，界面在生成前提示照片会发往百炼。服务端将获授权的人像与馆藏参考图交给配置的 `AI_TRY_ON_MODEL`，浏览器显示并支持下载生成图。问答面板支持语音转写，访客可确认转写内容后发送提问。

## 启动与数据

Windows 免安装发行版将 Vue 生产页面、模型、知识库、馆藏初始化数据与 Go 服务打成一个 EXE，使用 `CGO_ENABLED=0`，直接在本机 3001 端口提供页面和 API。双击中文 `一键启动.bat` 或 EXE，无需 Go、Node.js 或 pnpm。运行数据和可编辑配置释放到 EXE 旁，首次建立 40 件馆藏、40 条模型关联与 119 个热点。见 [免安装启动](免安装启动.md)。

源码开发需要 Go 1.22+、Node.js 18+ 和 pnpm。SQLite 使用纯 Go 驱动 `modernc.org/sqlite`，保留 WAL 和外键约束。`开发启动.bat` 以 `CGO_ENABLED=0` 启动 Go 服务与 Vite，并等待健康检查。仓库和外层的 `一键启动.bat` 优先发行版，缺少发行版时转入源码开发；`start.bat` 是兼容入口。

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

CI 执行 Go 测试与编译、前端 lint、类型检查和构建。浏览器验收需要运行中的前后端。60 道基础题检查馆藏查询、统计与拒答，20 道工艺解释和比较题用于对照检索方式。各轮配置和结果见 [AI 导览评测](EVALUATION.md) 与 [交互验收记录](NATIONAL-VERIFICATION.md)。
