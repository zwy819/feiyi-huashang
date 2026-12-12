import { readFile, stat, writeFile } from "node:fs/promises";
import path from "node:path";
import { parseArgs } from "node:util";

const { values } = parseArgs({
  options: {
    manifest: { type: "string" },
    url: { type: "string", default: process.env.APP_URL || "http://127.0.0.1:3001" },
    out: { type: "string", default: "vision-report.json" },
    delay: { type: "string", default: "6500" },
    "allow-live": { type: "boolean" },
    "check-only": { type: "boolean" },
  },
});
if (!values.manifest) throw new Error("请用 --manifest 指定图片标注 JSON");
if (!values["allow-live"] && !values["check-only"]) throw new Error("用 --check-only 核对馆藏映射，确认上传图片后传入 --allow-live");

const delay = Number(values.delay);
if (!Number.isSafeInteger(delay) || delay < 0) throw new Error("--delay 需要非负整数毫秒");
const manifest = path.resolve(values.manifest);
const { samples } = JSON.parse(await readFile(manifest, "utf8"));
if (!Array.isArray(samples) || !samples.length) throw new Error("清单至少需要一张图片");

const conditions = ["clear", "occluded", "detail", "out_of_catalog"];
const mimeType = { ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp" };
const seen = new Set();
for (const sample of samples) {
  if (!sample || typeof sample.id !== "string" || !sample.id.trim() || seen.has(sample.id)
    || typeof sample.image !== "string" || !Object.hasOwn(mimeType, path.extname(sample.image).toLowerCase())
    || !conditions.includes(sample.condition) || !Array.isArray(sample.garment_ids)
    || sample.garment_ids.some(id => !Number.isSafeInteger(id) || id <= 0)
    || (sample.condition === "out_of_catalog") !== (sample.garment_ids.length === 0)) {
    throw new Error(`无效图片标注 ${sample?.id || ""}`);
  }
  seen.add(sample.id);
}
for (const sample of samples) {
  for (const file of [sample.image, sample.close_up].filter(value => value !== undefined)) {
    if (typeof file !== "string" || !Object.hasOwn(mimeType, path.extname(file).toLowerCase())) {
      throw new Error(`图片格式无效（${sample.id}）`);
    }
    const info = await stat(path.resolve(path.dirname(manifest), file));
    if (!info.isFile() || !info.size || info.size > 8 * 1024 * 1024) throw new Error(`图片大小需为 1 B 至 8 MiB（${sample.id}）`);
  }
}

const catalog = new Map();
for (let page = 1; ; page++) {
  const response = await fetch(new URL(`/api/garments?page=${page}&limit=100`, values.url), { signal: AbortSignal.timeout(10000) });
  const { data } = await response.json();
  if (!response.ok || !Array.isArray(data?.items) || !Number.isSafeInteger(data.total)) throw new Error("无法读取当前馆藏");
  const previous = catalog.size;
  for (const item of data.items) {
    if (!Number.isSafeInteger(item.id) || item.id <= 0) throw new Error("馆藏编号无效");
    catalog.set(item.id, new URL(item.image_url || "/", values.url).pathname);
  }
  if (catalog.size >= data.total) break;
  if (catalog.size === previous) throw new Error("当前馆藏列表不完整");
}
let remapped = 0;
for (const sample of samples) {
  const cover = sample.image.replaceAll("\\", "/").match(/(?:^|\/)(covers\/museum\/[^/]+)$/);
  if (cover && sample.garment_ids.length === 1) {
    const matches = [...catalog].filter(([, pathname]) => pathname.endsWith(`/${cover[1]}`));
    if (matches.length !== 1) throw new Error(`馆藏封面需唯一匹配，当前匹配 ${matches.length} 件（${sample.id}）`);
    const [id] = matches[0];
    if (id !== sample.garment_ids[0]) remapped++;
    sample.garment_ids = [id];
  }
  if (sample.garment_ids.some(id => !catalog.has(id))) throw new Error(`标注编号不在当前馆藏中（${sample.id}）`);
}
if (values["check-only"]) {
  console.log(JSON.stringify({ samples: samples.length, garments: catalog.size, remapped }, null, 2));
  process.exit(0);
}

const status = await fetch(new URL("/api/ai/status", values.url), { signal: AbortSignal.timeout(10000) });
const { data: ai } = await status.json();
if (!status.ok || !ai?.configured || ai.mock_mode) throw new Error("拍照识衣需要已配置的真实 AI 服务");

const report = { started_at: new Date().toISOString(), total: samples.length, items: [] };
async function identify(file, original) {
  const blob = await readFile(path.resolve(path.dirname(manifest), file));
  const type = mimeType[path.extname(file).toLowerCase()];
  const started = performance.now();
  const item = {
    image_bytes: blob.length, candidate_ids: [], status: null, model: null, latency_ms: null,
    request_ms: null, error: null,
  };
  try {
    const reply = await fetch(new URL("/api/ai/vision-search", values.url), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ image: `data:${type};base64,${blob.toString("base64")}`, original }),
      signal: AbortSignal.timeout(90000),
    });
    item.status = reply.status;
    if (!reply.ok) {
      item.error = `HTTP ${reply.status}`;
    } else {
      const { data, code } = await reply.json();
      if (code !== 0 || !Array.isArray(data?.candidates)
        || data.candidates.some(candidate => !Number.isSafeInteger(candidate?.garment_id) || candidate.garment_id <= 0)) {
        item.error = "invalid_response";
      } else {
        item.candidate_ids = data.candidates.map(candidate => candidate.garment_id);
        item.attributes = data.attributes;
        if (data.refinement) item.refinement = data.refinement;
        item.model = data.model ?? null;
        item.latency_ms = data.latency_ms ?? null;
      }
    }
  } catch (error) {
    item.error = error.name === "TimeoutError" ? "timeout" : "request_failed";
  }
  item.request_ms = Math.round(performance.now() - started);
  return item;
}
for (const [index, sample] of samples.entries()) {
  const initial = await identify(sample.image);
  const item = { id: sample.id, condition: sample.condition, garment_ids: sample.garment_ids, ...initial };
  if (sample.close_up) {
    if (initial.error || !initial.attributes) {
      item.close_up = { candidate_ids: [], error: "initial_response_unavailable" };
    } else {
      if (delay) await new Promise(resolve => setTimeout(resolve, delay));
      item.close_up = await identify(sample.close_up, initial.attributes);
    }
  }
  report.items.push(item);
  await writeFile(values.out, JSON.stringify(report, null, 2) + "\n", "utf8");
  if (delay && index < samples.length - 1) await new Promise(resolve => setTimeout(resolve, delay));
}

function summarize(items) {
  const completed = items.filter(item => !item.error);
  const known = items.filter(item => item.condition !== "out_of_catalog");
  const unknown = completed.filter(item => item.condition === "out_of_catalog");
  const latencies = completed.map(item => item.request_ms).sort((a, b) => a - b);
  const hits = limit => known.filter(item =>
    !item.error && item.candidate_ids.slice(0, limit).some(id => item.garment_ids.includes(id))).length;
  const pairs = items.filter(item => item.close_up);
  const hasTarget = (item, ids) => ids.slice(0, 3).some(id => item.garment_ids.includes(id));
  const missed = pairs.filter(item => item.garment_ids.length && !item.error && !hasTarget(item, item.candidate_ids));
  const outside = pairs.filter(item => !item.garment_ids.length && !item.close_up.error);
  return {
    total: items.length,
    succeeded: completed.length,
    known_samples: known.length,
    top1: hits(1),
    top3: hits(3),
    out_of_catalog_samples: items.length - known.length,
    out_of_catalog_completed: unknown.length,
    out_of_catalog_false_recommendations: unknown.filter(item => item.candidate_ids.length > 0).length,
    paired_samples: pairs.length,
    paired_completed: pairs.filter(item => !item.close_up.error).length,
    paired_initial_top3_misses: missed.length,
    paired_top3_recovered: missed.filter(item => !item.close_up.error && hasTarget(item, item.close_up.candidate_ids)).length,
    paired_out_of_catalog_completed: outside.length,
    paired_out_of_catalog_false_recommendations: outside.filter(item => item.close_up.candidate_ids.length).length,
    request_p95_ms: latencies.length ? latencies[Math.ceil(latencies.length * 0.95) - 1] : null,
  };
}

report.finished_at = new Date().toISOString();
report.summary = summarize(report.items);
report.by_condition = Object.fromEntries(conditions.map(condition => [
  condition, summarize(report.items.filter(item => item.condition === condition)),
]));
await writeFile(values.out, JSON.stringify(report, null, 2) + "\n", "utf8");
console.log(JSON.stringify(report.summary, null, 2));
if (report.summary.succeeded !== report.total || report.summary.paired_completed !== report.summary.paired_samples) process.exitCode = 1;
