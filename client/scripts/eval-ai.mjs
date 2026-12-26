import { readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { createHash } from "node:crypto";
import { checkAnswer } from "./eval-checks.mjs";

const args = process.argv.slice(2);
function arg(name, fallback) {
  const i = args.indexOf(`--${name}`);
  return i >= 0 && args[i + 1] ? args[i + 1] : fallback;
}

async function readSnapshot(file, saved) {
  const { DatabaseSync } = await import("node:sqlite");
  const db = new DatabaseSync(file, { readOnly: true });
  try {
    const rows = db.prepare(`
      SELECT doc_key, source_type, title, source_url, publisher, content
      FROM knowledge_documents ORDER BY doc_key
    `).all();
    const digest = createHash("sha256").update(JSON.stringify(rows)).digest("hex");
    const expected = saved.source_snapshot?.sha256 ?? saved.method?.source_snapshot_sha256;
    if (digest !== expected) throw new Error("本地知识文档与评测快照不一致，请使用对应的种子库");
    return new Map(rows.map(doc => [doc.doc_key, doc]));
  } finally {
    db.close();
  }
}

function verifyQuotes(response, documents, counts) {
  const types = { "馆藏": "garment", "3D 讲解": "annotation", "项目整理": "article", "官方原文": "official_excerpt" };
  const sources = new Map(response.citations.map(source => [source.id, source]));
  const quotes = [...response.content.matchAll(/([\s\S]*?)\[(S\d+)\]/g)];
  if (quotes.length !== response.citations.length) throw new Error(`归档引文数量不一致：${response.id}`);
  for (const [, text, id] of quotes) {
    const citation = sources.get(id);
    if (!citation) throw new Error(`归档引文编号缺失或重复：${response.id} [${id}]`);
    sources.delete(id);
    if (citation.type === "统计" && citation.doc_key === null) {
      counts.statistics++;
      continue;
    }
    const doc = documents.get(citation.doc_key);
    if (!doc || doc.title !== citation.title || doc.source_type !== types[citation.type]
        || !text.trim() || !doc.content.includes(text.trim())) {
      throw new Error(`引文与知识文档不符：${response.id} [${id}]`);
    }
    counts.verbatim++;
  }
}

function rescoreArchive(saved, datasetText, questions, documents) {
  const digest = createHash("sha256").update(datasetText.replaceAll("\r\n", "\n")).digest("hex");
  const dataset = (saved.datasets ?? [saved.method]).find(entry => entry.sha256 === digest);
  if (!dataset) throw new Error("题集摘要与归档不一致，请使用归档对应的题集版本");
  const runs = saved.runs.filter(run => (run.dataset ?? saved.method?.path) === dataset.path);
  if (!runs.length) throw new Error(`归档没有对应轮次：${dataset.path}`);

  return runs.map(run => {
    const citations = documents ? { verbatim: 0, statistics: 0 } : undefined;
    const ids = new Set(run.items.map(item => item.id));
    if (ids.size !== questions.size || ids.size !== run.items.length) {
      throw new Error(`归档题号缺失或重复：${dataset.path} 第 ${run.round} 轮`);
    }
    const results = run.items.map(item => {
      const question = questions.get(item.id);
      const response = saved.responses[item.response];
      if (!question || response?.id !== item.id) throw new Error(`归档答复与题号不对应：${item.id}`);
      const key = createHash("sha256").update(JSON.stringify(response)).digest("hex").slice(0, 16);
      if (key !== item.response) throw new Error(`归档答复摘要不一致：${item.id}`);
      if (documents) verifyQuotes(response, documents, citations);
      const checks = checkAnswer(question, {
        content: response.content, sources: response.citations, done: item.completed, errors: item.errors ?? [],
      }, item.http);
      return {
        phase: run.phase, knowledge_model: run.knowledge_model, round: run.round,
        id: item.id, previous: item.pass, current: checks.automatic_ok,
      };
    });
    const misses = results.filter(item => !item.current).map(item => item.id);
    const summary = {
      phase: run.phase, knowledge_model: run.knowledge_model, round: run.round,
      total: results.length, passed: results.length - misses.length, misses, citations,
    };
    return { results, summary };
  });
}

const rescorePath = arg("rescore", null);
const sourceDB = arg("source-db", null);
if (args.includes("--source-db") && !sourceDB) throw new Error("--source-db 需要指定知识库路径");
if (sourceDB && !rescorePath) throw new Error("--source-db 需与 --rescore 一起使用");
if (rescorePath) {
  const datasetFile = arg("dataset", null);
  if (!datasetFile) throw new Error("离线重评需要 --dataset 指定评分题集");
  const saved = JSON.parse(await readFile(rescorePath, "utf8"));
  const datasetText = await readFile(datasetFile, "utf8");
  const rules = JSON.parse(datasetText);
  const questions = new Map(rules.questions.map(item => [item.id, item]));
  const isArchive = saved.runs && saved.responses;
  if (sourceDB && !isArchive) throw new Error("逐字核验需要含文档标识的多轮归档");
  const documents = sourceDB ? await readSnapshot(sourceDB, saved) : null;
  const archive = isArchive ? rescoreArchive(saved, datasetText, questions, documents) : null;
  const results = archive?.flatMap(run => run.results) ?? saved.items.map(item => {
    const question = questions.get(item.id);
    if (!question || question.question !== item.question) throw new Error(`题目与留存报告不一致：${item.id}`);
    const checks = checkAnswer(question, {
      content: item.answer, sources: item.sources, done: item.completed, errors: item.errors,
    }, item.status);
    return { id: item.id, previous: item.automatic_ok, current: checks.automatic_ok };
  });
  console.log(JSON.stringify({
    dataset_version: rules.version, total: results.length,
    previous_passed: results.filter(item => item.previous).length,
    rescored_passed: results.filter(item => item.current).length,
    changed: results.filter(item => item.previous !== item.current),
    by_run: archive?.map(run => run.summary),
  }, null, 2));
  process.exit(0);
}
const reviewPath = arg("review", null);
if (reviewPath) {
  const file = path.resolve(reviewPath);
  const reviewedReport = JSON.parse(await readFile(file, "utf8"));
  const reviewed = reviewedReport.items.filter(item => item.review?.reviewer?.trim()
    && typeof item.review.fact_correct === "boolean"
    && (!item.cited_ids.length || typeof item.review.citation_supported === "boolean"));
  const withCitations = reviewed.filter(item => item.cited_ids.length > 0);
  reviewedReport.reviewed = reviewed.length;
  reviewedReport.fact_reviewed = reviewed.length;
  reviewedReport.citation_reviewed = withCitations.length;
  reviewedReport.fact_correct_rate = reviewed.length ? reviewed.filter(item => item.review.fact_correct).length / reviewed.length : null;
  reviewedReport.citation_support_rate = withCitations.length ? withCitations.filter(item => item.review.citation_supported).length / withCitations.length : null;
  await writeFile(file, JSON.stringify(reviewedReport, null, 2) + "\n", "utf8");
  console.log(JSON.stringify({ reviewed: reviewed.length, fact_correct_rate: reviewedReport.fact_correct_rate, citation_support_rate: reviewedReport.citation_support_rate }, null, 2));
  process.exit(0);
}
const baseURL = arg("url", process.env.APP_URL || "http://localhost:3001");
const outPath = path.resolve(arg("out", "eval-report.json"));
const delay = Number(arg("delay", "0"));
const limit = Number(arg("limit", "0"));
const offset = Number(arg("offset", "0"));
const allowLive = args.includes("--allow-live");
const expectedMode = arg("retrieval", null);
const requireTrace = args.includes("--evidence-trace");
const modelStatus = await fetch(`${baseURL}/api/ai/status`, { signal: AbortSignal.timeout(10000) });
const { data: service } = await modelStatus.json();
if (!modelStatus.ok || !service?.configured) throw new Error("AI 导览当前不可用");
if (!service.mock_mode && !allowLive) throw new Error("真实评测需要 --allow-live");
if (expectedMode && service.retrieval_mode !== expectedMode) {
  throw new Error(`检索配置为 ${service.retrieval_mode}，预期 ${expectedMode}`);
}
if (requireTrace && !service.evidence_trace) {
  throw new Error("证据诊断需要服务端设置 AI_EVIDENCE_TRACE=true");
}
const datasetFile = arg("dataset", null);
const datasetText = await readFile(datasetFile ?? new URL("../../server/knowledge/eval/questions.json", import.meta.url), "utf8");
const dataset = JSON.parse(datasetText);
const questions = limit > 0 ? dataset.questions.slice(offset, offset + limit) : dataset.questions.slice(offset);
if (!questions.length) throw new Error("选定的题目范围为空");

function parseSSE(text) {
  const result = { sources: [], content: "", action: null, errors: [], done: null, tools: [] };
  for (const block of text.replace(/\r\n/g, "\n").split("\n\n")) {
    let event = "message";
    const data = [];
    for (const line of block.split("\n")) {
      if (line.startsWith("event:")) event = line.slice(6).trim();
      else if (line.startsWith("data:")) data.push(line.slice(5).trimStart());
    }
    if (!data.length) continue;
    let payload;
    try { payload = JSON.parse(data.join("\n")); } catch { continue; }
    if (event === "meta") {
      result.model = payload.model;
      result.knowledge_only = payload.knowledge_only;
      result.mock_mode = payload.mock_mode;
    } else if (event === "sources") result.sources = payload;
    else if (event === "evidence_trace") result.evidence_trace = payload;
    else if (event === "tool") result.tools.push(payload);
    else if (event === "delta") result.content += payload.text || "";
    else if (event === "action") result.action = payload;
    else if (event === "done") { result.done = payload; result.content = payload.content || result.content; }
    else if (event === "error") result.errors.push(payload);
  }
  return result;
}

const report = {
  started_at: new Date().toISOString(),
  dataset_version: dataset.version,
  dataset_sha256: createHash("sha256").update(datasetText).digest("hex"),
  offset,
  base_url: baseURL,
  configured_model: service.model,
  knowledge_model: service.knowledge_model || service.model,
  retrieval_mode: service.retrieval_mode,
  agent_enabled: service.agent_enabled,
  embedding_model: service.embedding_model,
  indexed_chunks: service.chunks,
  evidence_trace_enabled: service.evidence_trace ?? false,
  mock_mode: service.mock_mode,
  total: questions.length,
  review_instructions: "逐条核对参考答案、完整回答和所引来源；填写 review.fact_correct 与 review.citation_supported，并记录 reviewer。automatic_ok 表示自动检查通过。",
  items: [],
};
for (const item of questions) {
  const started = Date.now();
  let parsed = { sources: [], content: "", action: null, errors: [], done: null, tools: [] };
  let status = 0;
  try {
    const response = await fetch(baseURL + "/api/ai/chat", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
      body: JSON.stringify({ message: item.question, history: [], context: { page: "home" } }),
      signal: AbortSignal.timeout(120000),
    });
    status = response.status;
    if (!response.body) throw new Error("未收到 SSE 响应");
    const decoder = new TextDecoder();
    let stream = "";
    let pending = "";
    let firstDelta;
    for await (const chunk of response.body) {
      const decoded = decoder.decode(chunk, { stream: true });
      stream += decoded;
      if (firstDelta === undefined) {
        pending += decoded;
        const blocks = pending.split(/\r?\n\r?\n/);
        pending = blocks.pop() ?? "";
        if (blocks.some(block => block.startsWith("event: delta"))) firstDelta = Date.now() - started;
      }
    }
    parsed = parseSSE(stream + decoder.decode());
    parsed.first_delta_ms = firstDelta;
  } catch (error) {
    parsed.errors.push({ message: String(error) });
  }
  const checks = checkAnswer(item, parsed, status);
  const groups = [...(item.expected_sources ?? []).map(title => [title]), ...(item.expected_source_groups ?? [])];
  const findGroups = sources => groups.map(group =>
    sources.some(source => group.some(title => source.title?.includes(title))),
  );
  const finalHits = findGroups(parsed.sources);
  const trace = parsed.evidence_trace;
  const recalledHits = trace ? findGroups(trace.recalled) : null;
  const preCutoffHits = trace ? findGroups(trace.before_cutoff) : null;
  const retainedHits = Number.isInteger(trace?.retained_count)
    ? findGroups(trace.before_cutoff.slice(0, trace.retained_count)) : null;
  const citedHits = findGroups(parsed.sources.filter(source => checks.cited_ids.includes(source.id)));
  const lostGroups = (before, after) => before && after ? groups.filter((_, i) => before[i] && !after[i]) : null;
  report.items.push({
    id: item.id,
    category: item.category,
    question: item.question,
    reference: item.reference,
    expected_facts: item.expected_facts || [],
    expected_terms: item.expected_terms || [],
    expected_source_groups: item.expected_source_groups || [],
    ...checks,
    status,
    model: parsed.model || null,
    knowledge_only: parsed.knowledge_only ?? null,
    mock_mode: parsed.mock_mode ?? null,
    usage: parsed.done?.usage || null,
    used_model: !service.mock_mode && (parsed.done?.usage?.total_tokens ?? 0) > 0,
    vector_evidence: parsed.evidence_trace ? parsed.evidence_trace.recalled.some(source => source.vector_hit) : null,
    completed: !!parsed.done,
    answer: parsed.content,
    sources: parsed.sources,
    action: parsed.action,
    tools: parsed.tools,
    errors: parsed.errors,
    latency_ms: Date.now() - started,
    first_delta_ms: parsed.first_delta_ms ?? null,
    evidence_hit: groups.length ? finalHits.every(Boolean) : null,
    evidence_trace: parsed.evidence_trace ?? null,
    evidence_recalled_then_missing: lostGroups(recalledHits, finalHits),
    evidence_cutoff_losses: lostGroups(preCutoffHits, retainedHits),
    evidence_retained_uncited: parsed.done ? lostGroups(retainedHits, citedHits) : null,
    review: { reviewer: "", fact_correct: null, citation_supported: null, notes: "" },
  });
  console.log(`${checks.automatic_ok ? "AUTO_PASS" : "AUTO_FAIL"} ${item.id} ${item.category} (${Date.now() - started}ms)`);
  await writeFile(outPath, JSON.stringify(report, null, 2) + "\n", "utf8");
  if (delay > 0) await new Promise(resolve => setTimeout(resolve, delay));
}
report.finished_at = new Date().toISOString();
report.automatic_passed = report.items.filter(item => item.automatic_ok).length;
report.automatic_rate = report.total ? report.automatic_passed / report.total : 0;
report.model_cases = report.items.filter(item => item.used_model).length;
report.knowledge_model_cases = report.items.filter(item => item.used_model && item.knowledge_only).length;
report.vector_evidence_cases = report.items.filter(item => item.vector_evidence).length;
const evidenceCases = report.items.filter(item => item.evidence_hit !== null);
report.evidence_hits = evidenceCases.filter(item => item.evidence_hit).length;
report.evidence_cases = evidenceCases.length;
const tracedCases = evidenceCases.filter(item => item.evidence_trace);
report.evidence_traced_cases = tracedCases.length;
report.evidence_recalled_then_missing_cases = tracedCases.filter(item => item.evidence_recalled_then_missing?.length).length;
const cutoffCases = tracedCases.filter(item => item.evidence_cutoff_losses !== null);
report.evidence_cutoff_traced_cases = cutoffCases.length;
report.evidence_cutoff_loss_cases = cutoffCases.filter(item => item.evidence_cutoff_losses.length).length;
report.evidence_retained_uncited_cases = cutoffCases.filter(item => item.evidence_retained_uncited?.length).length;
report.by_category = Object.fromEntries([...new Set(report.items.map(item => item.category))].map(category => {
  const items = report.items.filter(item => item.category === category);
  const hits = items.filter(item => item.evidence_hit !== null);
  const p95 = key => {
    const values = items.map(item => item[key]).filter(value => value !== null).sort((a, b) => a - b);
    return values.length ? values[Math.ceil(values.length * 0.95) - 1] : null;
  };
  return [category, {
    total: items.length, automatic_passed: items.filter(item => item.automatic_ok).length,
    evidence_hits: hits.filter(item => item.evidence_hit).length, evidence_cases: hits.length,
    first_delta_p95_ms: p95("first_delta_ms"), latency_p95_ms: p95("latency_ms"),
  }];
}));
report.reviewed = 0;
report.fact_correct_rate = null;
report.citation_support_rate = null;
await writeFile(outPath, JSON.stringify(report, null, 2) + "\n", "utf8");
console.log(JSON.stringify({ out: outPath, automatic_passed: report.automatic_passed, total: report.total, automatic_rate: report.automatic_rate, reviewed: 0 }, null, 2));
if (report.automatic_passed !== report.total) process.exitCode = 1;
