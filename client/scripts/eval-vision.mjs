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
  },
});
if (!values.manifest) throw new Error("请用 --manifest 指定图片标注 JSON");
if (!values["allow-live"]) throw new Error("识衣评测会上传清单中的图片。确认后传入 --allow-live");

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
const imagePaths = samples.map(sample => path.resolve(path.dirname(manifest), sample.image));
await Promise.all(imagePaths.map(async (image, index) => {
  const info = await stat(image);
  if (!info.isFile() || !info.size || info.size > 8 * 1024 * 1024) {
    throw new Error(`图片大小需为 1 B 至 8 MiB（${samples[index].id}）`);
  }
}));

const status = await fetch(new URL("/api/ai/status", values.url), { signal: AbortSignal.timeout(10000) });
const { data: ai } = await status.json();
if (!status.ok || !ai?.configured || ai.mock_mode) throw new Error("拍照识衣需要已配置的真实 AI 服务");

const report = { started_at: new Date().toISOString(), total: samples.length, items: [] };
for (const [index, sample] of samples.entries()) {
  const blob = await readFile(imagePaths[index]);
  const type = mimeType[path.extname(sample.image).toLowerCase()];
  const started = performance.now();
  const item = {
    id: sample.id, condition: sample.condition, garment_ids: sample.garment_ids,
    image_bytes: blob.length, candidate_ids: [], status: null, model: null, latency_ms: null,
    request_ms: null, error: null,
  };
  try {
    const reply = await fetch(new URL("/api/ai/vision-search", values.url), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ image: `data:${type};base64,${blob.toString("base64")}` }),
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
        item.model = data.model ?? null;
        item.latency_ms = data.latency_ms ?? null;
      }
    }
  } catch (error) {
    item.error = error.name === "TimeoutError" ? "timeout" : "request_failed";
  }
  item.request_ms = Math.round(performance.now() - started);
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
  return {
    total: items.length,
    succeeded: completed.length,
    known_samples: known.length,
    top1: hits(1),
    top3: hits(3),
    out_of_catalog_samples: items.length - known.length,
    out_of_catalog_completed: unknown.length,
    out_of_catalog_false_recommendations: unknown.filter(item => item.candidate_ids.length > 0).length,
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
if (report.summary.succeeded !== report.total) process.exitCode = 1;
