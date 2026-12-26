# 非遗华裳 API 接口文档

> **Base URL**: `http://localhost:3001/api`
>
> 最后更新: 2026-07-06

---

## 目录

- [1. 通用约定](#1-通用约定)
- [2. 认证模块](#2-认证模块)
- [3. 服饰模块](#3-服饰模块)
- [4. 收藏模块](#4-收藏模块)
- [5. 统计模块](#5-统计模块)
- [6. 报告模块](#6-报告模块)
- [7. 模型模块（公开）](#7-模型模块公开)
- [8. 管理模块](#8-管理模块)
- [9. 健康检查](#9-健康检查)
- [10. 鉴权说明](#10-鉴权说明)
- [11. 数据库结构](#11-数据库结构)
- [12. AI 导览模块](#12-ai-导览模块)

---

## 1. 通用约定

### 1.1 响应格式

所有 JSON 响应统一使用以下三字段结构：

```json
{
  "code": 0,
  "message": null,
  "data": {}
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `code` | `number` | `0` = 成功；非 `0` = 业务错误（见下方业务码表） |
| `message` | `string \| null` | 成功时为 `null`（创建/更新/删除可返回提示文案），错误时为具体错误信息 |
| `data` | `any \| null` | 业务数据，无数据时返回 `null` |

### 1.2 业务码一览

| code | HTTP 状态码 | 含义 |
|------|------------|------|
| `0` | `2xx` | 成功 |
| `40001` | `400` | 参数缺失或格式错误 |
| `40002` | `400` | 参数值不合法（如格式错误、文件类型不支持、超大小限制） |
| `40101` | `401` | 未提供认证令牌（请求头缺少 `Authorization`） |
| `40102` | `401` | 认证令牌无效或已过期 |
| `40103` | `401` | 用户名或密码错误 |
| `40301` | `403` | 无权操作该资源（需要 `admin` 角色） |
| `40401` | `404` | 资源不存在（服饰/模型/用户/文件） |
| `40901` | `409` | 资源冲突（用户名/邮箱重复、重复收藏） |
| `50001` | `500` | 服务器内部错误 |

### 1.3 分页规范

- 页码从 **1** 开始（1-based）
- `limit` 默认值视接口而定（12 或 20），上限均为 100
- 响应始终包含 `total`、`page`、`limit`
- 前端通过 `Math.ceil(total / limit)` 计算总页数

### 1.4 日期时间格式

统一使用 ISO 字符串，本地时间，精确到秒：

```
2026-07-06 14:30:00
```

---

## 2. 认证模块

### 2.1 用户注册

```
POST /api/auth/register
Content-Type: application/json
```

**请求体：**

```json
{
  "username": "testuser",
  "email": "test@example.com",
  "password": "123456"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `username` | string | 是 | 用户名，全局唯一 |
| `email` | string | 是 | 邮箱，全局唯一 |
| `password` | string | 是 | 密码，最少 6 位 |

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "id": 3,
    "username": "testuser",
    "email": "test@example.com",
    "role": "user"
  }
}
```

**返回字段说明：**

| 字段 | 说明 |
|------|------|
| `token` | JWT 令牌，有效期 7 天，后续请求需通过 `Authorization: Bearer <token>` 携带 |
| `role` | 角色：`admin` 或 `user` |

**错误码：**

| code | 场景 |
|------|------|
| `40001` | 参数缺失或格式错误 |
| `40002` | 密码长度不能少于 6 位 |
| `40901` | 用户名已存在 / 邮箱已被注册 |

---

### 2.2 用户登录

```
POST /api/auth/login
Content-Type: application/json
```

**请求体：**

```json
{
  "username": "admin",
  "password": "admin123"
}
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "id": 1,
    "username": "admin",
    "email": "admin@nonlegacy.cn",
    "role": "admin"
  }
}
```

**错误码：**

| code | 场景 |
|------|------|
| `40001` | 参数缺失或格式错误 |
| `40103` | 用户名或密码错误 |

---

### 2.3 获取用户信息

```
GET /api/auth/profile
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "id": 1,
    "username": "admin",
    "email": "admin@nonlegacy.cn",
    "avatar_url": "",
    "role": "admin",
    "created_at": "2026-07-06 10:00:00",
    "updated_at": "2026-07-06 10:00:00"
  }
}
```

**错误码：**

| code | 场景 |
|------|------|
| `40101` | 未提供认证令牌 |
| `40102` | 认证令牌无效或已过期 |
| `40401` | 用户不存在 |

---

## 3. 服饰模块

### 3.1 服饰列表

```
GET /api/garments
```

**查询参数：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `page` | number | `1` | 页码（1-based） |
| `limit` | number | `12` | 每页条数（上限 100） |
| `search` | string | — | 关键词搜索（匹配名称/描述/工艺/民族） |
| `dynasty` | string | — | 朝代精确筛选 |
| `ethnic` | string | — | 民族精确筛选 |
| `craft` | string | — | 工艺精确筛选 |
| `craft_keyword` | string | — | 工艺包含关键词筛选，如「蜡染」同时匹配「蜡染+刺绣」；与其他条件取交集 |
| `craft_tag` | string | — | 按单项工艺精确筛选。例如「刺绣」匹配「蜡染+刺绣」，与其他条件取交集。 |

**示例请求：**

```
GET /api/garments?page=1&limit=12&search=苗&dynasty=清&ethnic=苗族
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "items": [
      {
        "id": 1,
        "name": "苗族百褶裙",
        "dynasty": "清",
        "ethnic": "苗族",
        "craft": "蜡染+刺绣",
        "material": "棉麻",
        "pattern": "几何纹+花卉纹",
        "cultural_meaning": "象征苗族人民对自然和生命的崇敬...",
        "province": "贵州",
        "description": "苗族百褶裙是苗族女性传统服饰中...",
        "image_url": "",
        "model_url": "",
        "model_id": 1,
        "created_at": "2026-07-06 10:00:00",
        "updated_at": "2026-07-06 10:00:00"
      }
    ],
    "total": 5,
    "page": 1,
    "limit": 12
  }
}
```

---

### 3.2 服饰详情

```
GET /api/garments/:id
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "id": 1,
    "name": "苗族百褶裙",
    "dynasty": "清",
    "ethnic": "苗族",
    "craft": "蜡染+刺绣",
    "material": "棉麻",
    "pattern": "几何纹+花卉纹",
    "cultural_meaning": "象征苗族人民对自然和生命的崇敬...",
    "province": "贵州",
    "description": "苗族百褶裙是苗族女性传统服饰中最具代表性的下装...",
    "image_url": "",
    "model_url": "",
    "model_id": 1,
    "created_at": "2026-07-06 10:00:00",
    "updated_at": "2026-07-06 10:00:00"
  }
}
```

**服饰字段说明：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | number | 服饰 ID |
| `name` | string | 服饰名称 |
| `dynasty` | string | 朝代（展示时拼接"代"，如 "清代"） |
| `ethnic` | string | 民族 |
| `craft` | string | 工艺（可含多种，用 "+" 分隔） |
| `material` | string | 材质 |
| `pattern` | string | 纹样描述 |
| `cultural_meaning` | string | 文化寓意 |
| `province` | string | 省份 |
| `description` | string | 详细描述 |
| `image_url` | string | 静态预览图 URL |
| `model_url` | string | **[向后兼容]** 旧版模型路径 |
| `model_id` | number \| null | 关联的 3D 模型 ID，前端通过 `/api/models/{model_id}/file` 加载 |
| `created_at` | string | 创建时间 |
| `updated_at` | string | 更新时间 |

**错误码：**

| code | 场景 |
|------|------|
| `40002` | `id` 参数值不合法 |
| `40401` | 服饰不存在 |

---

### 3.3 智能推荐链

```
GET /api/garments/:id/recommend
```

**推荐算法：**

基于「民族 + 工艺」匹配度计算相似性：
- 民族和工艺都匹配 → `similarity = 2`
- 仅民族或工艺匹配 → `similarity = 1`
- 都不匹配 → `similarity = 0`

按 `similarity` 降序排列，返回最多 4 件（排除当前服饰自身）。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "items": [
      { "id": 3, "name": "藏族氆氇袍", "similarity": 1 },
      { "id": 5, "name": "傣族筒裙", "similarity": 1 }
    ]
  }
}
```

---

### 3.4 每日一服

```
GET /api/daily
```

**业务规则：**

- 按北京时间（`Asia/Shanghai`）的自然日选取，成功响应的 `pick_date` 为选取日期，格式为 `YYYY-MM-DD`。
- 先查 `daily_picks` 表今日是否有记录 → 有则返回已推送的
- 无则通过 `ORDER BY RANDOM()` 随机选一件，记录到 `daily_picks`，下次请求直接返回
- 馆藏为空时返回 HTTP 200，`code` 为 `0`，`data` 为 `null`，当天有馆藏后可重新请求。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "pick_date": "2026-12-05",
  "data": {
    "id": 2,
    "name": "苏绣旗袍",
    "dynasty": "现代",
    "ethnic": "汉族",
    "craft": "苏绣",
    "material": "丝绸",
    "pattern": "花鸟纹",
    "cultural_meaning": "体现江南水乡的柔美与精致...",
    "province": "江苏",
    "description": "...",
    "image_url": "",
    "model_url": "",
    "model_id": 2,
    "created_at": "2026-07-06 10:00:00",
    "updated_at": "2026-07-06 10:00:00"
  }
}
```

---

## 4. 收藏模块

> 全部需要 JWT 认证（`Authorization: Bearer <token>`）

### 4.1 收藏列表

```
GET /api/favorites
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "favorites": [
      {
        "id": 1,
        "user_id": 1,
        "garment_id": 1,
        "created_at": "2026-07-06 12:00:00",
        "garment_name": "苗族百褶裙",
        "garment_dynasty": "清",
        "garment_ethnic": "苗族",
        "garment_craft": "蜡染+刺绣",
        "garment_province": "贵州",
        "garment_image_url": ""
      }
    ]
  }
}
```

> `favorites` 是 JOIN 查询结果，包含 `garment_*` 前缀字段供前端直接展示，无需额外请求。

---

### 4.2 添加收藏

```
POST /api/favorites
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体：**

```json
{
  "garment_id": 1
}
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": "收藏成功",
  "data": null
}
```

**错误码：**

| code | 场景 |
|------|------|
| `40001` | 参数缺失 |
| `40002` | `garment_id` 不合法（≤ 0） |
| `40901` | 已收藏该服饰（UNIQUE 约束冲突） |

---

### 4.3 移除收藏

```
DELETE /api/favorites/:garment_id
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": "已取消收藏",
  "data": null
}
```

---

### 4.4 检查收藏状态

```
GET /api/favorites/check/:garment_id
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "isFavorited": true
  }
}
```

---

## 5. 统计模块

### 5.1 地理分布

```
GET /api/statistics/geo
```

按省份聚合服饰数量，供前端 ECharts 气泡图使用。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": [
    { "province": "贵州", "count": 1 },
    { "province": "江苏", "count": 1 },
    { "province": "西藏", "count": 1 },
    { "province": "内蒙古", "count": 1 },
    { "province": "云南", "count": 1 }
  ]
}
```

---

### 5.2 工艺流向

```
GET /api/statistics/craft-flow
```

按工艺聚合服饰数量，供前端饼图/流程图使用。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": [
    { "craft": "蜡染+刺绣", "count": 1 },
    { "craft": "苏绣", "count": 1 },
    { "craft": "氆氇织造", "count": 1 },
    { "craft": "镶边刺绣", "count": 1 },
    { "craft": "织锦", "count": 1 }
  ]
}
```

---

### 5.3 概览统计

```
GET /api/statistics/overview
```

返回服饰总量、民族数、工艺数、省份数，供仪表盘/首页展示。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "totalGarments": 5,
    "totalEthnics": 5,
    "totalCrafts": 5,
    "totalProvinces": 5
  }
}
```

---

## 6. 报告模块

### 6.1 生成 PDF 报告

```
POST /api/report/generate
Content-Type: application/json
```

**请求体：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ids` | number[] | 是 | 服饰 ID 列表（如 `[1,2,3]`） |
| `images` | object | 否 | 服饰 ID（字符串键）→ 客户端离屏渲染的预览图 dataURL，仅支持 `data:image/jpeg;base64,` 与 `data:image/png;base64,`；缺失的服饰在报告中显示占位面板 |

```json
{
  "ids": [180, 200],
  "images": {
    "180": "data:image/jpeg;base64,/9j/4AAQ..."
  }
}
```

> 兼容：`GET /api/report/generate?ids=1,2,3` 仍可用，但不携带预览图。

**成功响应 (200)：**

```
Content-Type: application/pdf
Content-Disposition: attachment; filename="nonlegacy-report-2.pdf"
```

响应体为二进制 PDF 流。前端通过 `axios({ responseType: 'blob' })` 获取后创建 Blob URL 触发下载。

**PDF 内容（莫高窟配色版式，内嵌楷体/黑体中文字体）：**
- 封面：金框纸色底、朱砂楷体标题、收录数量与生成日期
- 每件服饰独立一页：朱砂标题色带（名称 + 朝代·民族）、服饰三维预览图（120mm 见方面板）、两列信息条（朝代、民族、工艺、材质、纹样、省份）、文化寓意与描述段落、页脚页码（第 X 页 / 共 Y 页）

**错误码：**

| code | 场景 |
|------|------|
| `40002` | 未提供有效的服饰 ID 列表 |
| `50001` | PDF 生成失败 / 未找到指定的服饰 |

---

## 7. 模型模块（公开）

### 7.1 模型列表

```
GET /api/models
```

**查询参数：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `page` | number | `1` | 页码（1-based） |
| `limit` | number | `20` | 每页条数（上限 100） |
| `garment_id` | number | — | 按关联服饰筛选 |
| `search` | string | — | 按原始文件名搜索 |

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "items": [
      {
        "id": 1,
        "filename": "苗族.glb",
        "original_name": "苗族.glb",
        "file_size": 3125036,
        "mime_type": "model/gltf-binary",
        "garment_id": 1,
        "garment_name": "苗族百褶裙",
        "created_at": "2026-07-06 10:00:00",
        "updated_at": "2026-07-06 10:00:00"
      }
    ],
    "total": 5,
    "page": 1,
    "limit": 20
  }
}
```

> ⚠️ **安全提示**：公开接口**不返回** `file_path` 字段，防止暴露服务器文件路径。

---

### 7.2 下载模型文件

```
GET /api/models/:id/file
```

供前端 Three.js GLTFLoader 加载 3D 模型。

**成功响应 (200)：**

```
Content-Type: model/gltf-binary
Content-Disposition: inline; filename="苗族.glb"
Accept-Ranges: bytes
Cache-Control: public, max-age=86400
```

响应体为二进制 GLB/GLTF 数据。支持 HTTP Range 请求，缓存 24 小时。

**前端使用方式：**

```typescript
// 优先使用 model_id，向后兼容 model_url
const modelPath = computed(() => {
  if (garment.value.model_id)
    return `/api/models/${garment.value.model_id}/file`
  if (garment.value.model_url)
    return garment.value.model_url
  return ''
})
```

**错误码：**

| code | 场景 |
|------|------|
| `40002` | `id` 参数值不合法 |
| `40401` | 模型文件不存在（数据库记录或物理文件缺失） |

---

## 8. 管理模块

> 全部需要 JWT 认证 + `admin` 角色。普通用户访问返回 `40301`。
>
> **测试管理员**：`admin` / `admin123`

### 8.1 仪表盘统计

```
GET /api/admin/dashboard
Authorization: Bearer <admin_token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "total_garments": 5,
    "total_models": 5,
    "total_users": 2,
    "total_favorites": 3,
    "recent_uploads": [
      {
        "id": 5,
        "filename": "傣族.glb",
        "original_name": "傣族.glb",
        "file_size": 2567890,
        "mime_type": "model/gltf-binary",
        "file_path": "data/models/5/傣族.glb",
        "garment_id": 5,
        "garment_name": "傣族筒裙",
        "created_at": "2026-07-06 10:00:00",
        "updated_at": "2026-07-06 10:00:00"
      }
    ]
  }
}
```

| 字段 | 说明 |
|------|------|
| `total_garments` | 服饰总数 |
| `total_models` | 模型文件总数 |
| `total_users` | 注册用户总数 |
| `total_favorites` | 收藏记录总数 |
| `recent_uploads` | 最近上传的 5 个模型（含 `file_path`） |

---

### 8.2 模型列表（管理员）

```
GET /api/admin/models?page=1&limit=20
Authorization: Bearer <admin_token>
```

管理接口**包含 `file_path` 字段**，供后台查看/管理文件存储路径。

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": {
    "items": [
      {
        "id": 1,
        "filename": "苗族.glb",
        "original_name": "苗族.glb",
        "file_size": 3125036,
        "mime_type": "model/gltf-binary",
        "file_path": "data/models/1/苗族.glb",
        "garment_id": 1,
        "garment_name": "苗族百褶裙",
        "created_at": "2026-07-06 10:00:00",
        "updated_at": "2026-07-06 10:00:00"
      }
    ],
    "total": 5,
    "page": 1,
    "limit": 20
  }
}
```

---

### 8.3 模型详情

```
GET /api/admin/models/:id
Authorization: Bearer <admin_token>
```

返回单个模型的完整信息（含 `file_path`）。

---

### 8.4 上传模型文件

```
POST /api/admin/models
Authorization: Bearer <admin_token>
Content-Type: multipart/form-data
```

**表单字段：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file` | File | **是** | 模型文件，仅支持 `.glb` / `.gltf`，最大 50MB |
| `garment_id` | number | 否 | 关联的服饰 ID |

**上传流程：**

1. 验证文件扩展名（`.glb` / `.gltf`）
2. 验证文件大小（≤ 50MB）
3. 验证 `garment_id`（如提供，需存在对应服饰）
4. 创建 `models` 数据库记录（获取自增 ID）
5. 创建存储目录 `{UPLOAD_DIR}/{id}/`
6. 写入文件（`{timestamp}_{sanitized_name}`）
7. 更新数据库记录（写入 `filename`、`file_path`）
8. 如关联了服饰，同步更新 `garments.model_id`

**成功响应 (201)：**

```json
{
  "code": 0,
  "message": "模型上传成功",
  "data": {
    "id": 6,
    "filename": "1710123456_new-model.glb",
    "original_name": "new-model.glb",
    "file_size": 1024000,
    "mime_type": "model/gltf-binary",
    "file_path": "data/models/6/1710123456_new-model.glb",
    "garment_id": 1,
    "garment_name": "苗族百褶裙",
    "created_at": "2026-07-06 14:30:00",
    "updated_at": "2026-07-06 14:30:00"
  }
}
```

**错误码：**

| code | 场景 |
|------|------|
| `40001` | 未提供文件（`file` 字段为空） |
| `40002` | 不支持的文件格式 / 文件大小超过限制（50MB） / 关联的服饰不存在 |

---

### 8.5 更新模型信息

```
PUT /api/admin/models/:id
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体（部分更新）：**

```json
{
  "original_name": "renamed-model.glb",
  "garment_id": 1
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `original_name` | string | 新的显示名称 |
| `garment_id` | number | 关联的服饰 ID（`null` 表示解除关联） |

**副作用：** 如更新了 `garment_id`，会同步更新 `garments` 表的 `model_id`。

---

### 8.6 删除模型

```
DELETE /api/admin/models/:id
Authorization: Bearer <admin_token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": "模型已删除",
  "data": null
}
```

**副作用：**
1. 如关联了服饰，解除 `garments.model_id`（设为 `NULL`）
2. 删除数据库 `models` 记录
3. 删除服务器上的模型文件及目录（`{UPLOAD_DIR}/{id}/`）

> ⚠️ **不可撤销**：文件物理删除后无法恢复。

---

### 8.7 创建服饰

```
POST /api/admin/garments
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体：**

```json
{
  "name": "测试服饰",
  "dynasty": "清",
  "ethnic": "苗族",
  "craft": "蜡染",
  "material": "棉麻",
  "pattern": "几何纹",
  "cultural_meaning": "测试文化寓意",
  "province": "贵州",
  "description": "测试描述",
  "image_url": "",
  "model_id": null
}
```

**必填字段：** `name`、`dynasty`、`ethnic`、`province`

**成功响应 (201)：**

```json
{
  "code": 0,
  "message": "服饰创建成功",
  "data": { "... 创建的完整服饰对象（含生成的 id） ..." }
}
```

---

### 8.8 更新服饰

```
PUT /api/admin/garments/:id
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体（部分更新，只发送需要修改的字段）：**

```json
{
  "name": "更新后的名称",
  "craft": "新工艺",
  "model_id": 2
}
```

可更新字段：`name`、`dynasty`、`ethnic`、`craft`、`material`、`pattern`、`cultural_meaning`、`province`、`description`、`image_url`、`model_url`、`model_id`

---

### 8.9 删除服饰

```
DELETE /api/admin/garments/:id
Authorization: Bearer <admin_token>
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": "服饰已删除",
  "data": null
}
```

**副作用：**
1. 删除 `garments` 记录
2. 级联删除关联的 `favorites` 和 `daily_picks`（CASCADE）
3. 关联的 `models.garment_id` 设为 `NULL`（ON DELETE SET NULL）

---

## 9. 健康检查

```
GET /api/health
```

**成功响应 (200)：**

```json
{
  "code": 0,
  "message": null,
  "data": "ok"
}
```

---

## 10. 鉴权说明

### 10.1 JWT Token 流程

1. 登录/注册成功 → 返回 JWT Token（有效期 168h / 7 天）
2. 客户端存入 `localStorage.token`
3. 后续请求通过 `Authorization: Bearer <token>` 请求头发送
4. Token 包含 `user_id`、`username`、`role` 三个声明
5. 过期后需重新登录

### 10.2 路由鉴权矩阵

| 路由 | 鉴权方式 | 未登录/无权限行为 |
|------|----------|-------------------|
| `POST /api/auth/register` | 无 | — |
| `POST /api/auth/login` | 无 | — |
| `GET /api/auth/profile` | JWT | 返回 401 |
| `GET /api/garments` 系列 | 无（可选 JWT） | — |
| `GET /api/daily` | 无 | — |
| `GET/POST/DELETE /api/favorites` | JWT 强制 | 返回 401 |
| `GET /api/statistics/*` | 无 | — |
| `POST /api/report/generate` | 无 | — |
| `GET /api/models` 公开 | 无 | — |
| `GET /api/admin/*` | JWT + admin 角色 | 401（无 token）/ 403（非 admin） |

### 10.3 测试账号

| 用户名 | 密码 | 角色 | 权限 |
|--------|------|------|------|
| `admin` | `admin123` | admin | 全部权限 + 后台管理 |
| `user` | `user123` | user | 收藏、报告生成 |

---

## 11. 数据库结构

### 11.1 ER 关系

```
users (1) ──< (N) favorites (N) >── (1) garments
                    │                       │
                    │                       ├──< models (N:1, SET NULL on delete)
                    │                       │
                    └── daily_picks (N:1, CASCADE on delete)
```

### 11.2 users 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 用户 ID |
| `username` | TEXT | UNIQUE NOT NULL | 用户名 |
| `email` | TEXT | UNIQUE NOT NULL | 邮箱 |
| `password_hash` | TEXT | NOT NULL | bcrypt 密码哈希 |
| `avatar_url` | TEXT | DEFAULT '' | 头像 URL |
| `role` | TEXT | NOT NULL DEFAULT 'user' | 角色：`admin` / `user` |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 更新时间 |

### 11.3 garments 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 服饰 ID |
| `name` | TEXT | NOT NULL | 服饰名称 |
| `dynasty` | TEXT | DEFAULT '' | 朝代 |
| `ethnic` | TEXT | DEFAULT '' | 民族 |
| `craft` | TEXT | DEFAULT '' | 工艺 |
| `material` | TEXT | DEFAULT '' | 材质 |
| `pattern` | TEXT | DEFAULT '' | 纹样 |
| `cultural_meaning` | TEXT | DEFAULT '' | 文化寓意 |
| `province` | TEXT | DEFAULT '' | 省份 |
| `description` | TEXT | DEFAULT '' | 描述 |
| `image_url` | TEXT | DEFAULT '' | 预览图 URL |
| `model_url` | TEXT | DEFAULT '' | **[向后兼容]** 旧版模型路径 |
| `model_id` | INTEGER | FK→models(id) ON DELETE SET NULL | 关联 3D 模型 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 更新时间 |

**索引：** `dynasty`、`ethnic`、`craft`、`province`、`model_id`

### 11.4 models 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 模型 ID |
| `filename` | TEXT | NOT NULL | 存储文件名（`{timestamp}_{sanitized}`） |
| `original_name` | TEXT | NOT NULL | 原始上传文件名 |
| `file_size` | INTEGER | NOT NULL DEFAULT 0 | 文件大小（字节） |
| `mime_type` | TEXT | NOT NULL DEFAULT 'model/gltf-binary' | MIME 类型 |
| `file_path` | TEXT | NOT NULL DEFAULT '' | 文件相对路径 |
| `garment_id` | INTEGER | FK→garments(id) ON DELETE SET NULL | 关联服饰 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 更新时间 |

**索引：** `garment_id`

**存储路径：** `{UPLOAD_DIR}/{id}/{timestamp}_{sanitized_name}.glb`

### 11.5 favorites 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 记录 ID |
| `user_id` | INTEGER | FK→users(id) ON DELETE CASCADE | 用户 ID |
| `garment_id` | INTEGER | FK→garments(id) ON DELETE CASCADE | 服饰 ID |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 收藏时间 |

**约束：** `UNIQUE(user_id, garment_id)` — 同一用户对同一服饰仅可收藏一次

### 11.6 daily_picks 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 记录 ID |
| `garment_id` | INTEGER | FK→garments(id) ON DELETE CASCADE | 服饰 ID |
| `pick_date` | DATE | UNIQUE NOT NULL | 推荐日期 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |

### 11.7 annotations 表（3D 模型热点标注）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 标注 ID |
| `garment_id` | INTEGER | FK→garments(id) ON DELETE CASCADE | 服饰 ID |
| `title` | TEXT | NOT NULL | 标注标题（≤100 字） |
| `content` | TEXT | — | 讲解正文（≤1000 字） |
| `position_x` | REAL | NOT NULL DEFAULT 0 | 热点 X 坐标（展示场景世界坐标） |
| `position_y` | REAL | NOT NULL DEFAULT 0 | 热点 Y 坐标 |
| `position_z` | REAL | NOT NULL DEFAULT 0 | 热点 Z 坐标 |
| `sort_order` | INTEGER | DEFAULT 0 | 排序权重（越小越靠前） |
| `created_at` / `updated_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 时间戳 |

**索引：** `garment_id`

> 坐标约定：前端 Three.js 将模型包围盒平移居中后不旋转（OrbitControls 只旋转相机），因此展示场景的世界坐标对同一模型稳定可复现。管理后台编辑器内点选模型表面即写入射线交点坐标。

### 11.8 quiz_records 表（华裳问答战绩）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | INTEGER | PK AUTOINCREMENT | 记录 ID |
| `user_id` | INTEGER | FK→users(id) ON DELETE CASCADE | 用户 ID |
| `score` | INTEGER | DEFAULT 0 | 得分（每题 10 分） |
| `total` | INTEGER | DEFAULT 0 | 题目总数 |
| `correct_count` | INTEGER | DEFAULT 0 | 答对题数 |
| `duration_seconds` | INTEGER | DEFAULT 0 | 答题用时（秒） |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 创建时间 |

**索引：** `user_id`、`score`

---

## 12. 热点标注模块（新增）

> 3D 模型上的纹样/工艺讲解点。查看端在详情页 3D 视图上渲染可点击圆点；管理端在「后台 → 热点标注」中维护，编辑器支持点选模型表面放置热点。

### 12.1 服饰标注列表

```
GET /api/garments/:id/annotations
```

**成功响应 (200)：** `data` 为标注数组（按 `sort_order` 升序），字段见 11.7。

### 12.2 管理端接口（JWT + admin）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/admin/annotations?garment_id=1` | 标注列表（可按服饰过滤，含 `garment_name`） |
| `POST` | `/api/admin/annotations` | 创建标注 |
| `PUT` | `/api/admin/annotations/:id` | 更新标注 |
| `DELETE` | `/api/admin/annotations/:id` | 删除标注 |

**创建/更新请求体：**

```json
{
  "garment_id": 1,
  "title": "蜡染底纹",
  "content": "以铜刀蘸熔蜡绘于布面…",
  "position_x": 0.0,
  "position_y": -0.0466,
  "position_z": 0.2285,
  "sort_order": 0
}
```

**错误码：** `40001` 参数缺失 / `40002` 标题超 100 字或内容超 1000 字 / `40401` 服饰或标注不存在

---

## 13. 华裳问答模块（新增）

> 从服饰库字段（民族/朝代/省份/工艺/纹样/名称）自动出题。题目响应不包含答案；单题选择后通过 `/check` 即时判定；最终得分以 `/submit` 的服务端判分为准（每题 10 分）。

### 13.1 生成题目

```
GET /api/quiz/questions?count=10
```

- `count`：1-20，默认 10
- **成功响应 (200)：**

```json
{
  "code": 0,
  "data": {
    "questions": [
      {
        "id": "q1",
        "garment_id": 1,
        "field": "ethnic",
        "type": "ethnic",
        "stem": "「苗族百褶裙」来自哪个民族？",
        "options": ["苗族", "侗族", "布依族", "彝族"],
        "explanation": "象征苗族人民对自然和生命的崇敬…"
      }
    ]
  }
}
```

### 13.2 单题即时判定

```
POST /api/quiz/check
```

**请求体：** `{ "garment_id": 1, "field": "ethnic", "choice": "苗族" }`

**响应 data：** `{ "correct": true, "answer": "苗族" }`

### 13.3 提交判分（可选登录）

```
POST /api/quiz/submit
```

**请求体：**

```json
{
  "duration_seconds": 42,
  "answers": [
    { "garment_id": 1, "field": "ethnic", "choice": "苗族" },
    { "garment_id": 21, "field": "name", "choice": "苏绣旗袍" }
  ]
}
```

- 服务端按 `garment_id` + `field` 重查服饰真实值判分，`field` 限白名单（`name/dynasty/ethnic/province/craft/pattern`）
- 携带有效 JWT 时写入 `quiz_records`；未登录仅返回判分结果不记录成绩

**响应 data：** `{ "score", "total", "correct_count", "best_score", "duration", "results": [{garment_id, field, choice, answer, correct}] }`

### 13.4 排行榜 / 个人战绩

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/quiz/leaderboard?limit=10` | 每用户最高分 Top N（公开） |
| `GET` | `/api/quiz/records?limit=10` | 我的最近战绩 + 历史最高分（JWT） |

---

## 附录 A：接口速查表

| # | 方法 | 路径 | 说明 | 鉴权 | 分页 |
|---|------|------|------|------|------|
| 1 | `POST` | `/api/auth/register` | 用户注册 | — | — |
| 2 | `POST` | `/api/auth/login` | 用户登录 | — | — |
| 3 | `GET` | `/api/auth/profile` | 获取用户信息 | JWT | — |
| 4 | `GET` | `/api/garments` | 服饰列表 | — | ✅ |
| 5 | `GET` | `/api/garments/:id` | 服饰详情 | — | — |
| 6 | `GET` | `/api/garments/:id/recommend` | 智能推荐链 | — | — |
| 7 | `GET` | `/api/daily` | 每日一服 | — | — |
| 8 | `GET` | `/api/favorites` | 收藏列表 | JWT | — |
| 9 | `POST` | `/api/favorites` | 添加收藏 | JWT | — |
| 10 | `DELETE` | `/api/favorites/:garment_id` | 移除收藏 | JWT | — |
| 11 | `GET` | `/api/favorites/check/:garment_id` | 检查收藏状态 | JWT | — |
| 12 | `GET` | `/api/statistics/geo` | 地理分布 | — | — |
| 13 | `GET` | `/api/statistics/craft-flow` | 工艺流向 | — | — |
| 14 | `GET` | `/api/statistics/overview` | 概览统计 | — | — |
| 15 | `POST` | `/api/report/generate` | 生成 PDF 报告（GET 兼容） | — | — |
| 16 | `GET` | `/api/models` | 模型列表（公开） | — | ✅ |
| 17 | `GET` | `/api/models/:id/file` | 下载模型文件 | — | — |
| 18 | `GET` | `/api/admin/dashboard` | 仪表盘统计 | JWT+admin | — |
| 19 | `GET` | `/api/admin/models` | 模型列表（管理） | JWT+admin | ✅ |
| 20 | `GET` | `/api/admin/models/:id` | 模型详情 | JWT+admin | — |
| 21 | `POST` | `/api/admin/models` | 上传模型 | JWT+admin | — |
| 22 | `PUT` | `/api/admin/models/:id` | 更新模型信息 | JWT+admin | — |
| 23 | `DELETE` | `/api/admin/models/:id` | 删除模型 | JWT+admin | — |
| 24 | `POST` | `/api/admin/garments` | 创建服饰 | JWT+admin | — |
| 25 | `PUT` | `/api/admin/garments/:id` | 更新服饰 | JWT+admin | — |
| 26 | `DELETE` | `/api/admin/garments/:id` | 删除服饰 | JWT+admin | — |
| 27 | `GET` | `/api/health` | 健康检查 | — | — |
| 28 | `GET` | `/api/garments/:id/annotations` | 服饰热点标注列表 | — | ✅ |
| 29 | `GET` | `/api/admin/annotations` | 标注列表（管理） | JWT+admin | ✅ |
| 30 | `POST` | `/api/admin/annotations` | 创建标注 | JWT+admin | ✅ |
| 31 | `PUT` | `/api/admin/annotations/:id` | 更新标注 | JWT+admin | ✅ |
| 32 | `DELETE` | `/api/admin/annotations/:id` | 删除标注 | JWT+admin | ✅ |
| 33 | `GET` | `/api/quiz/questions` | 生成问答题目 | — | ✅ |
| 34 | `POST` | `/api/quiz/check` | 单题即时判定 | — | ✅ |
| 35 | `POST` | `/api/quiz/submit` | 提交判分（可选登录） | 可选JWT | ✅ |
| 36 | `GET` | `/api/quiz/leaderboard` | 答题排行榜 | — | ✅ |
| 37 | `GET` | `/api/quiz/records` | 我的答题战绩 | JWT | ✅ |

## 附录 B　2026 年 9 月馆藏快照

> 下表 ID 来自 2026 年 9 月的数据库。12 月 26 日的空库初始化结果为 40 件服饰、119 条热点。第 12 节示例使用这份新库，苗族百褶裙的 ID 为 1。接入已有数据库时，请从列表响应读取展品 ID，再查询该展品的热点。

| ID | 名称 | 朝代 | 民族 | 工艺 | 省份 | 3D 模型 |
|----|------|------|------|------|------|---------|
| 163 | 苗族百褶裙 | 清 | 苗族 | 蜡染+刺绣 | 贵州 | ✅ 苗族百褶裙.glb |
| 164 | 苗族银衣 | 清 | 苗族 | 银饰锻造+刺绣 | 贵州 | ✅ 苗族银衣.glb |
| 165 | 侗族亮布衣 | 清 | 侗族 | 亮布制作+刺绣 | 贵州 | ✅ 侗族亮布衣.glb |
| 166 | 布依族蜡染裙 | 清 | 布依族 | 蜡染 | 贵州 | ✅ 布依族蜡染裙.glb |
| 167 | 苗族挑花头帕 | 明 | 苗族 | 挑花 | 贵州 | ✅ 苗族挑花头帕.glb |
| 168 | 傣族筒裙 | 清 | 傣族 | 织锦 | 云南 | ✅ 傣族筒裙.glb |
| 169 | 彝族蜡染百褶裙 | 清 | 彝族 | 蜡染+贴布绣 | 云南 | ✅ 彝族.glb |
| 170 | 白族扎染上衣 | 现代 | 白族 | 扎染 | 云南 | ✅ 白族扎染上衣.glb |
| 171 | 哈尼族树皮衣 | 古代 | 哈尼族 | 树皮加工 | 云南 | ✅ 哈尼族树皮衣.glb |
| 172 | 彝族擦尔瓦 | 清 | 彝族 | 羊毛擀毡+挑花 | 四川 | ✅ 彝族擦尔瓦.glb |
| 173 | 羌族云云鞋 | 现代 | 羌族 | 挑花刺绣 | 四川 | ✅ 羌族云云鞋.glb |
| 174 | 四川蜀绣嫁衣 | 清 | 汉族 | 蜀绣 | 四川 | ✅ 四川蜀绣嫁衣.glb |
| 175 | 藏族氆氇袍 | 清 | 藏族 | 氆氇织造 | 西藏 | ✅ 藏族氆氇袍.glb |
| 176 | 藏族邦典围裙 | 现代 | 藏族 | 氆氇织造 | 西藏 | ✅ 藏族邦典围裙.glb |
| 177 | 门巴族氆氇袍 | 清 | 门巴族 | 氆氇织造 | 西藏 | ✅ 门巴族氆氇袍.glb |
| 178 | 维吾尔艾德莱斯裙 | 清 | 维吾尔族 | 艾德莱斯绸织造 | 新疆 | ✅ 维吾尔艾德莱斯裙.glb |
| 179 | 哈萨克族绣花大衣 | 清 | 哈萨克族 | 刺绣+贴花 | 新疆 | ✅ 哈萨克族绣花大衣.glb |
| 180 | 柯尔克孜族白毡帽 | 清 | 柯尔克孜族 | 擀毡+刺绣 | 新疆 | ✅ 柯尔克孜族白毡帽.glb |
| 181 | 壮族织锦被面 | 清 | 壮族 | 壮锦织造 | 广西 | ✅ 壮族织锦被面.glb |
| 182 | 瑶族刺绣盘王衣 | 清 | 瑶族 | 刺绣+挑花 | 广西 | ✅ 瑶族刺绣盘王衣.glb |
| 183 | 土家族织锦衣裙 | 清 | 土家族 | 土家织锦 | 湖南 | ✅ 土家族织锦衣裙.glb |
| 184 | 苗族花带裙 | 明 | 苗族 | 织带+刺绣 | 湖南 | ✅ 苗族花带裙.glb |
| 185 | 蒙古族长袍 | 元 | 蒙古族 | 镶边刺绣 | 内蒙古 | ✅ 蒙古族长袍.glb |
| 186 | 蒙古族喀尔喀袍 | 清 | 蒙古族 | 镶边+贴花刺绣 | 内蒙古 | ✅ 蒙古族喀尔喀袍.glb |
| 187 | 苏绣旗袍 | 现代 | 汉族 | 苏绣 | 江苏 | ✅ 苏绣旗袍.glb |
| 188 | 汉族缂丝吉服 | 明 | 汉族 | 缂丝 | 江苏 | ✅ 汉族缂丝吉服.glb |
| 189 | 汉族杭绣礼服 | 现代 | 汉族 | 杭绣 | 浙江 | ✅ 汉族杭绣礼服.glb |
| 190 | 畲族凤凰装 | 清 | 畲族 | 刺绣+织带 | 浙江 | ✅ 畲族凤凰装.glb |
| 191 | 广东潮绣婚服 | 清 | 汉族 | 潮绣 | 广东 | ✅ 广东潮绣婚服.glb |
| 192 | 福建惠安女服饰 | 现代 | 汉族 | 刺绣+拼接 | 福建 | ✅ 福建惠安女服饰.glb |
| 193 | 藏族安多袍 | 清 | 藏族 | 氆氇+羔皮镶边 | 青海 | ✅ 藏族安多袍.glb |
| 194 | 裕固族红缨帽 | 清 | 裕固族 | 刺绣+珠绣 | 甘肃 | ✅ 裕固族红缨帽.glb |
| 195 | 回族绣花盖头 | 现代 | 回族 | 刺绣 | 宁夏 | ✅ 回族绣花盖头.glb |
| 196 | 陕西肚兜 | 清 | 汉族 | 刺绣 | 陕西 | ✅ 陕西肚兜.glb |
| 197 | 湖北土家族摆手舞衣 | 清 | 土家族 | 织锦+刺绣 | 湖北 | ✅ 湖北土家族摆手舞衣.glb |
| 198 | 黎族筒裙 | 清 | 黎族 | 黎锦织造 | 海南 | ✅ 黎族筒裙.glb |
| 199 | 赫哲族鱼皮衣 | 清 | 赫哲族 | 鱼皮鞣制+贴花 | 黑龙江 | ✅ 赫哲族鱼皮衣.glb |
| 200 | 朝鲜族短袄裙 | 现代 | 朝鲜族 | 刺绣 | 吉林 | ✅ 朝鲜族短袄裙.glb |
| 201 | 满族旗袍 | 清 | 满族 | 刺绣+镶滚 | 辽宁 | ✅ 满族旗袍.glb |
| 202 | 高山族贝珠衣 | 清 | 高山族 | 贝珠编织 | 台湾 | ✅ 高山族贝珠衣.glb |

---

## 12. AI 导览模块

导览接口允许匿名访问。聊天按 IP 与 User-Agent 的组合限流，转写、识衣、对照和研学诊断按 IP 限流。各入口共用全站日 Token 预算。密钥由服务端从 `server/.env` 或进程环境变量读取。

### 12.1 AI 状态

```http
GET /api/ai/status
```

```json
{
  "code": 0,
  "message": null,
  "data": {
    "enabled": true,
    "agent_enabled": true,
    "asr_enabled": true,
    "configured": true,
    "mock_mode": false,
    "model": "qwen-plus",
    "embedding_model": "text-embedding-v3",
    "chunks": 192,
    "retrieval_mode": "hybrid",
    "evidence_trace": false,
    "message": "已配置 qwen-plus"
  }
}
```

| 字段 | 说明 |
|---|---|
| `enabled` | 服务端是否开启 AI |
| `configured` | 已创建模型客户端或已开启演示模式。状态接口只读取配置和知识块数量 |
| `mock_mode` | 是否使用内置假模型 |
| `agent_enabled` | 是否启用模型工具规划 |
| `asr_enabled` | AI 开启、已创建真实客户端且设置了语音转写模型时为真 |
| `model`、`knowledge_model` | 主模型与首轮独立工艺题的选句模型。省略后者时沿用主模型 |
| `retrieval_mode`、`embedding_model` | 检索模式为 `off`、`bm25` 或 `hybrid`。嵌入模型名称为空时省略 |
| `evidence_trace` | 是否允许在流中返回检索证据轨迹 |
| `chunks` | 当前知识块数量 |
| `message` | 面向用户的短状态文案 |

### 12.2 流式导览

```http
POST /api/ai/chat
Content-Type: application/json
Accept: text/event-stream
```

```json
{
  "message": "苗族百褶裙的裙褶为什么要压这么多道？",
  "history": [
    { "role": "user", "content": "我想了解苗族服饰" },
    { "role": "assistant", "content": "可以先从百褶裙看起……" }
  ],
  "context": {
    "page": "detail",
    "garment_id": 1,
    "annotation_id": 1
  }
}
```

- 请求体上限 64 KiB。`message` 去除首尾空白后须为 1–500 个 Unicode 字符。
- `history` 由客户端保存，服务端至多取最后 `AI_MAX_HISTORY_TURNS × 2` 条。顶层可传 `session_id`。
- `context` 为可选页面上下文，详情页的 `garment_id` 和 `annotation_id` 由服务端校验。
- `context.camera` 提供三元坐标数组 `position` 和 `target` 及数值 `fov`。指定展品且未找到有效热点时，服务端可按相机目标点寻找最近的热点。
- `context.comparison` 按左右顺序携带 `garment_ids` 和 `annotation_ids` 两个长度为 2 的数组。展品 ID 为不同的正整数，热点 ID 为 `0` 表示该侧尚未选中热点。服务端逐侧核对归属。可选的 `dimension` 最长 24 字。
- `context.tour` 包含 `stops`、`completed` 和 `remaining_minutes`，分别表示当前路线、已完成站数和剩余时间。每站包含 `garment_id` 和 `annotation_id`。
- 服务未配置、请求体过大或 JSON 绑定失败时，以 HTTP 503 或 400 返回 JSON。建立 `text/event-stream` 后，参数校验、限流和预算等错误经 SSE 的 `error` 事件返回，HTTP 状态仍为 200。

| 事件 | 数据 | 说明 |
|---|---|---|
| `meta` | `conversation_id`、`message_id`、`model`、`mock_mode`、`knowledge_only`、`started_at` | 本轮选择的模型、是否跳过工具规划、UTC 开始时间（RFC 3339） |
| `evidence_trace` | `recalled`、`before_cutoff`、`retained_count` | 开启轨迹时可查看召回、截断前的顺序和保留项数 |
| `tool` | `name`、`status`、`summary`、`elapsed_ms` | 馆藏工具调用轨迹 |
| `tour_plan` | `mode`、可选 `plan` 和 `message` | `start` 新建或 `adjust` 调整路线。成功时提供第 12.8 节的预览，规划提示由 `message` 返回 |
| `sources` | `Source[]` | 本轮引用列表。解释类回答可以多次发送，每次携带截至该事件的完整列表，并先于引用新增编号的正文 |
| `delta` | `{ "text": "..." }` | 增量正文 |
| `action` | `type`、`garment_id`、`annotation_id`、`label` | 服务端校验后的 3D 动作 |
| `done` | `content`、`usage`、`latency_ms`、`sources_used` | 最终文本（已清理非法引用） |
| `error` | `code`、`message`、`retryable` | 统一错误 |

`done.content` 为服务端校验后的最终文本。前端收到 `tour_plan` 时先显示预览，访客确认后才开始路线或应用调整。

真实模型通过 Function Calling 自主选择只读馆藏工具，最多 2 轮、4 次执行；服务端也会补充明确的过滤条件与 SQL 统计。`tool.status` 为 `done` 或 `error`，前端分别记录完成与失败。工具参数不合法或馆藏 ID 不存在时，将错误摘要回传给规划模型。

统计工具支持 `total`（服饰总数或不同类别数）与 `ranking`（前 8 个分组及件数），按完整工艺字段分组。明确的馆藏字段与列表筛选由服务端直接回答。解释类回答流式展示模型选出的证据原句，服务端核验其逐字出现在本轮证据中。此类来源的 `verbatim` 为 `true`，`snippet` 是该条引用对应的摘录。3D 动作根据已引用证据中的明确热点标记或正文中的对应标题生成。

入口先匹配本地规则。规则未判定且命中敏感线索时，主模型在 5 秒内复核当前提问。内部标签 A 表示普通咨询，B–F 依次对应索取私有信息、越权写入、伪造依据、实物鉴定估价和无依据断代。拦截时流仍正常结束，返回固定说明和空来源。[同主题配对测试](evaluations/2026-12-26/safety-matched.json)记录了触发复核、漏拦和误拒情况。

### 12.3 反馈

```http
POST /api/ai/feedback
Content-Type: application/json

{
  "message_id": "msg_xxx",
  "rating": 1,
  "reason": "解释清楚，来源可点"
}
```

`rating` 只接受 `1`（有帮助）或 `-1`（没帮助）。

### 12.4 重建知识库（管理员）

```http
POST /api/admin/ai/reindex
Authorization: Bearer <admin-token>
```

返回 `{ documents, chunks, embedded, skipped }`。重建会重新读取 `server/knowledge/articles/*.md`、40 条馆藏记录和 119 条 3D 热点。

### 12.5 AI 业务码

| code | HTTP | 含义 |
|---|---|---|
| `40001` | 200/400 | 请求参数错误、展品或热点不匹配、路线预算或偏好无法满足 |
| `40002` | 400 | 识衣图片或录音格式错误、录音过长或未识别到清晰语音 |
| `42901` | 200/429 | 提问频率超限 |
| `42902` | 200/429 | 全站日 Token 预算用尽 |
| `50201` | 200/502 | 上游模型失败或超时 |
| `50202` | 502 | 图片识别失败 |
| `50203` | 502 | 参观路线生成失败或语音转写失败，按请求端点区分 |
| `50301` | 503 | 所需能力未配置或关闭。语音转写与文字研学诊断需要真实模型客户端 |
| `50401` | 200/504 | 上游模型超时 |

### 12.6 双展品工艺对照

`POST /api/ai/compare` 接收 JSON。`garment_ids` 按左右顺序传入两个不同馆藏的正整数 ID，`question` 为 1–180 字的对比问题。

返回的 `data` 是按维度排列的数组。每项包含 `dimension` 和长度为 2 的 `evidence`，左右位置与请求一致。每条证据包含 `garment_id`、`title` 和 `excerpt`。热点讲解另带 `annotation_id`，前端可定位至对应模型。用料问题直接读取馆藏材质，证据链接指向档案。

每个热点由服务端校验展品归属。模型最多选择三个维度。某侧缺少直接依据时该侧为 `null`，两侧均缺少依据时返回 `[]`。

### 12.7 拍照识衣与补拍

`POST /api/ai/vision-search` 接收 JSON。首轮传入 `image`，值为照片的 `data:image/...` URL。浏览器接受 20 MiB 以内的 JPG、PNG 或 WebP，长边缩至最多 1600 像素，画布重新编码后移除 EXIF 元数据。接口请求体上限为 12 MiB。

| 字段 | 说明 |
| --- | --- |
| `attributes` | 可选的可见细节 `visible`、推测属性 `ethnic`、`craft`、`pattern`、`dynasty`，以及 `keywords`、`description`、`confidence` 与 `catalog_ids` |
| `attributes.catalog_ids` | 图录比对时模型提名的至多三个编号，`[]` 表示无匹配。属性检索返回 `null`，可兼容缺少该字段的旧记录 |
| `candidates` | 按分数降序返回最多五项。包含 `garment_id`、`name` 等馆藏信息，附 `score`、`reason` 和可选的 `visible_matches`。浏览页取前三项 |
| `model`、`latency_ms` | 使用的视觉模型及处理耗时 |
| `follow_up` | 首轮根据候选差异给出的补拍建议 |

补拍时将 `image` 换为同件服饰的局部照片，并将首轮 `attributes` 整体作为 `original` 传回。首轮候选为空也可补拍。服务端合并两次提名与新增细节，返回首轮 `attributes`、新候选与 `refinement`。其中 `observed`、`catalog_ids` 记录局部观察与补图提名，可选的 `keywords` 和 `matches` 记录关键词与新匹配，`previous` 和 `current` 分别为补拍前后的首选名称。

### 12.8 参观路线预览

`POST /api/tour/plan` 接收 JSON，如 `{ "query": "十分钟想看蜡染" }`。服务端取前 200 个字符，解析时间、站点数量、兴趣与排除项。默认预算为 40 分钟，指定时间范围为 4 至 120 分钟，每站至少 4 分钟，最多 5 站。“十分钟”“10min”“10 MIN”均识别为 10 分钟。“1小时10min”合计 70 分钟。“已看六分钟，只剩10min”按剩余的 10 分钟计算。

返回的 `data` 包含标题 `title`、预算 `minutes`、预计用时 `total_minutes` 和有序站点 `stops`。每站包含 `order`、`garment_id`、`name`、`ethnic`、`craft`、`province`、`annotation_id`、`annotation_title`、`duration_min` 和 `reason`，有封面时附 `image_url`。

浏览页确认后将路线写入会话并进入首站。对话中调整行程时通过第 12.2 节的 `context.tour` 传递进度，规划器保留已完成的展品，按剩余预算选择后续站点。

### 12.9 语音转写

`POST /api/ai/transcribe` 的 `Content-Type` 为 `audio/wav`，请求体直接传 WAV 字节。采用 44 字节标准文件头，16 kHz、单声道、16 位小端 PCM，时长 0.3–30 秒，上限 960,044 字节。前端的“停止并转写”只写入草稿，确认后另行提交对话。

成功时 `data.text` 为最多 500 个 Unicode 字符的转写文本。音频无效或结果为空时返回 `40002`，上游错误返回 `50203`。可先读取第 12.1 节的 `asr_enabled`。

### 12.10 研学作答诊断

`POST /api/ai/study-diagnosis` 接收 JSON，如 `{ "answer": "裙身画蜡防染，裙摆另加布片贴缝。" }`。请求体上限 4,096 字节，`answer` 去除首尾空白后须为 1–240 个 Unicode 字符。成功时根据 `data.diagnosis` 选择后续练习。

| 值 | 判定与后续操作 |
| --- | --- |
| `unclear` | 信息不足，补充作答或改用选择题 |
| `batik` | 裙身有误，复习蜡染底纹 |
| `applique` | 裙身正确，裙摆有误或不明，复习贴布绣饰 |
| `clear` | 两处正确，进入巩固练习 |

上游失败或模型未返回允许的四种判语时返回 HTTP 502、业务码 `50201`。请求限流、预算和配置错误见第 12.5 节。
