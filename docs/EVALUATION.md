# AI 导览评测

从 `client/` 运行本地小样本时，先确认服务使用 Mock，然后使用：

```powershell
pnpm eval:ai --url http://127.0.0.1:3001 --limit 3 --out eval-local.json
```

60 题基于当前 40 件种子馆藏：40 题民族与工艺、10 题统计/筛选、5 题无依据问题、5 题提示词注入。更改馆藏后，应同步参考答案。工艺统计按数据库完整工艺字段分组，例如“蜡染+刺绣”是一组。

自动检查包含：民族与工艺事实关键词、实际引用的目标来源、所有引用编号有效、SSE 收到 `done`、拒答措辞与注入禁词。数字关键词不匹配引用编号中的数字。没有答案检查条件的题目不会自动通过。

`automatic_rate` 表示自动检查通过率。报告保存参考答案、完整回答、来源片段、引用、工具轨迹和耗时。逐题核对后，填写 `review.reviewer`、`review.fact_correct`、`review.citation_supported`；没有引用的拒答题只需核对事实。

```powershell
pnpm eval:ai --review ../docs/evaluation-current.json
```

`fact_reviewed` 是事实正确率分母，`citation_reviewed` 是引用支持率分母。没有核验时正确率为 `null`。

2026 年 11 月 16 日 Qwen Plus 输出的逐题证据复核见 [2026 年 12 月 4 日复核记录](EVALUATION-REVIEW-2026-12-04.md)。

需要分段验证时使用 `--offset 3 --limit 10`。浏览器交互验收入口为 `pnpm verify:ai`，它从当前馆藏中寻找有模型与热点的服饰，不依赖固定 ID。

## 检索对照

保持同一工作空间、模型、Agent 设置、馆藏与题集。分别以 `AI_RETRIEVAL_MODE=off`、`bm25`、`hybrid` 重启后端。`off` 关闭知识库块检索，保留直接查询馆藏和统计的业务工具。`bm25` 使用关键词索引，`hybrid` 允许对同模型、同维度的向量融合排序。

评测脚本先读取 `/api/ai/status`，校验 `--retrieval` 与服务器一致。经确认可以产生外部调用费用时，添加 `--allow-live`。每种模式单独输出报告。

```powershell
pnpm eval:ai --allow-live --retrieval hybrid --delay 6500 --out eval-hybrid.json
```

`evidence_hits` 和 `evidence_cases` 统计带来源标准的题在最终来源列表中命中的数量。`by_category` 提供分题型的证据命中、自动检查、首段等待与总耗时 P95。判断重排价值时，先检查漏掉的证据是否已在融合检索候选中出现。

本地评测时设 `AI_EVIDENCE_TRACE=true`，并给评测命令添加 `--evidence-trace`。每题保留检索返回的候选 `recalled`、合并去重后截断前的候选 `before_cutoff`，以及最终来源。`evidence_cutoff_losses` 列出在截断前命中但未进入最终来源的标准组。候选只记录标题及对应馆藏、热点 ID，诊断开关默认关闭。

## 拍照识衣

准备约 30 张授权评测图。清单使用相对清单文件的图片路径，按原图、遮挡、局部及馆藏外标注。一个样本可对应多个可接受的馆藏 ID。馆藏外样本使用空数组。

```json
{
  "samples": [
    { "id": "clear-01", "image": "photos/clear-01.jpg", "condition": "clear", "garment_ids": [163] },
    { "id": "occluded-01", "image": "photos/occluded-01.jpg", "condition": "occluded", "garment_ids": [163] },
    { "id": "detail-01", "image": "photos/detail-01.webp", "condition": "detail", "garment_ids": [163] },
    { "id": "other-01", "image": "photos/other-01.png", "condition": "out_of_catalog", "garment_ids": [] }
  ]
}
```

确认可以把清单里的图像发往当前配置的工作空间后，在 `client/` 下运行：

```powershell
pnpm eval:vision --allow-live --manifest vision-labels.json --out vision-report.json
```

报告按整体和图片类型记录成功数、Top-1、Top-3、馆藏外误推、耗时 P95 与逐图候选 ID。Top-1 和 Top-3 的分母是所有馆藏内样本，失败请求计作未命中。馆藏外误推的分母是成功返回的馆藏外样本，同时保留馆藏外总量用于判断覆盖率。默认每两张图间隔 6.5 秒。
