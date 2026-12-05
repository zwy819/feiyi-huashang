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

### 馆藏封面基线

[清晰图清单](vision-clear-manifest.json)覆盖本地评测库的 40 件馆藏，每件使用一张馆藏封面。清单的 `garment_ids` 对应该库的 ID（163–202）。如果换库或重新入库，先按图片路径核对 ID。使用同一批图和馆藏快照，可对照模型或排序规则调整前后的表现。

在 `client/` 目录运行下面的命令。若本地 API 使用其他端口，追加 `--url` 指定地址。

```powershell
pnpm eval:vision --allow-live --manifest ../docs/vision-clear-manifest.json --out vision-clear-report.json
```

2026 年 12 月 5 日，使用百炼北京工作空间的 `qwen3-vl-plus` 和当前馆藏字段排序评测 40 张 WebP 封面，40 个请求全部成功。命中要求返回对应馆藏 ID。耗时从评测脚本发出 API 请求算到收到并读取响应。[逐图报告](vision-clear-baseline-2026-12-05.json)

| 指标 | 结果 |
| --- | ---: |
| Top-1 命中 | 15/40（37.5%） |
| Top-3 命中 | 19/40（47.5%） |
| 返回候选中包含目标 | 23/40（57.5%） |
| 有候选但缺目标 | 13/40 |
| 无候选 | 4/40 |
| 请求耗时中位数 / P95 | 4,418 ms / 5,663 ms |

21 张未进入前三的图中，17 张的目标未进入返回结果，4 张排在第四或第五。苗族百褶裙被错误排为首选 5 次，其中包括藏族氆氇袍和苗族花带裙。哈尼族树皮衣、藏族邦典围裙、藏族安多袍和回族绣花盖头未返回候选。该轮样本全部来自馆藏封面，馆藏外误推、遮挡和手机实拍表现留待独立照片评测。

### Qwen 视觉模型同图对照

2026 年 12 月 5 日，在同一北京工作空间比较三个模型。每组使用相同的 40 张封面、馆藏快照、视觉提示和 Go 排序。临时评测构建对三组显式传入 `enable_thinking: false`，保持 `temperature: 0.1` 和 `max_tokens: 500`。三组并行执行，每组内按清单顺序发起请求。延迟为本次运行的观测值。[逐图属性、候选和评分](vision-model-comparison-2026-12-05.json)

| 模型 | 请求成功 | Top-1 | Top-3 | Top-5 | 请求耗时中位数 / P95 |
| --- | ---: | ---: | ---: | ---: | ---: |
| `qwen3-vl-plus` | 40/40 | 16/40（40%） | 19/40（47.5%） | 23/40（57.5%） | 3.83 s / 5.60 s |
| `qwen3.7-plus` | 40/40 | 22/40（55%） | 28/40（70%） | 29/40（72.5%） | 5.04 s / 6.11 s |
| `qwen4-max` | 40/40 | 23/40（57.5%） | 28/40（70%） | 30/40（75%） | 3.52 s / 4.38 s |

两个候选模型相对同批 `qwen3-vl-plus` 各新增 13 个前三命中，同时各丢失 4 个原有命中。按归档的模型属性对全部 40 件馆藏重算当前 Go 规则，三组重算的前五候选及分数均与 API 一致。`qwen3-vl-plus` 有 15 张的正确馆藏得零分，`qwen3.7-plus` 为 5 张，`qwen4-max` 为 6 张。另有 2、6、4 张的正确馆藏得分高于零但排在第五之后。

- **属性提取的差异。** `qwen3-vl-plus` 描述了哈尼族树皮衣的廓形和颜色，但词表字段为空。两个新模型都给出了「树皮衣」关键词，这件馆藏均排第一。藏族邦典围裙也在两个新模型下排第一。
- **同义形制词。** `qwen4-max` 为藏族安多袍提取了「毛皮镶边」，馆藏字段使用「羔皮镶边」，当前匹配给目标零分。常用形制和材料词可按馆藏语义补少量别名。
- **通用属性抬高错项。** `qwen4-max` 提取了苏绣旗袍的盘扣和花鸟纹，按当前规则重算仍排第 12。广东潮绣婚服在两款候选模型下均排第 2，首位是陕西肚兜。可见部位与服饰形制值得单独用于打分，民族、工艺和年代的模型推测需要保留可核对依据。

`qwen3.7-plus` 适合作为较低单价的升级候选，`qwen4-max` 适合作为首选命中和延迟对照。转默认前，用独立照片复测两者的前三命中、馆藏外误推、耗时和费用。此次对照未保留视觉请求的 Token 用量。图像向量召回可另做一组，使用馆藏封面建索引，以不同来源的照片为查询图。

### 独立照片评测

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
