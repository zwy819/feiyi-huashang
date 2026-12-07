import assert from "node:assert/strict";
import { parseArgs } from "node:util";
import { chromium } from "playwright-core";

const { values } = parseArgs({
  options: {
    url: { type: "string", default: process.env.APP_URL || "http://127.0.0.1:5173" },
    "allow-live": { type: "boolean" },
    start: { type: "string", default: "我有半小时，想看蜡染和银饰。请帮我安排一条可以逐站观看的参观路线。" },
    adjust: { type: "string", default: "第一站已经参观完了。我现在只剩十分钟，剩下想优先看蜡染，请调整余下路线。" },
  },
});
const origin = new URL(values.url).origin;
const executablePath = process.env.CHROME_PATH || "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe";

function parseEvents(text) {
  return text.split(/\r?\n\r?\n/).flatMap(block => {
    const lines = block.split(/\r?\n/);
    const event = lines.find(line => line.startsWith("event:"))?.slice(6).trim();
    const data = lines.filter(line => line.startsWith("data:")).map(line => line.slice(5).trimStart()).join("\n");
    return event && data ? [{ event, data: JSON.parse(data) }] : [];
  });
}

const browser = await chromium.launch({
  executablePath,
  headless: true,
  args: ["--enable-unsafe-swiftshader", "--use-angle=swiftshader", "--no-sandbox"],
});
const page = await browser.newPage({ viewport: { width: 1440, height: 1000 }, reducedMotion: "reduce" });
const timings = {};
const report = { mode: "fixture", chat_requests: 0, rounds: timings };
const dialog = page.getByRole("dialog", { name: "织语 AI 导览" });
const toolExpander = dialog.getByRole("button", { name: /查看过程/ });
const sourceDrawer = page.getByRole("dialog", { name: "回答来源" });

const matchEndpoint = (url, endpoint) => new URL(url).origin === origin && new URL(url).pathname === endpoint;

async function chat(label, trigger) {
  const start = performance.now();
  const [response] = await Promise.all([
    page.waitForResponse(response => matchEndpoint(response.url(), "/api/ai/chat"), { timeout: 90000 }),
    trigger(),
  ]);
  assert.ok(response.ok(), `${label} returned HTTP ${response.status()}`);
  const index = report.chat_requests - 1;
  await page.waitForFunction(turn => window.__tourVerification?.[turn] !== undefined, index, { timeout: 90000 });
  const events = parseEvents(await page.evaluate(turn => window.__tourVerification[turn], index));
  const names = events.map(({ event }) => event);
  const done = events.find(({ event }) => event === "done")?.data;
  const sources = events.findLast(({ event }) => event === "sources")?.data;
  assert.equal(names[0], "meta", `${label} did not start with metadata`);
  assert.ok(sources && names.indexOf("delta") > names.indexOf("sources") && names.at(-1) === "done");
  assert.ok(!names.includes("error") && typeof done?.content === "string" && done.content.length > 0);
  assert.equal(events[0].data.mock_mode, report.mode === "fixture");
  await dialog.and(page.locator('[data-streaming="false"]')).waitFor();
  const tools = events.filter(({ event }) => event === "tool").map(({ data }) => data);
  timings[label] = {
    total_ms: Math.round(performance.now() - start),
    model: events[0].data.model,
    usage: done.usage,
    tools: tools.map(({ name, status }) => ({ name, status })),
  };
  return {
    done, sources, tools, request: response.request().postDataJSON(),
    preview: events.find(({ event }) => event === "tour_plan")?.data,
  };
}

async function send(value) {
  await dialog.getByRole("textbox", { name: "输入你的问题" }).fill(value);
  await dialog.getByRole("button", { name: "发送", exact: true }).click();
}

const readProgress = () => page.evaluate(() => JSON.parse(sessionStorage.getItem("feiyi-route") || "null"));

async function checkPreview(response, mode, minutes) {
  const { preview, tools, done } = response;
  assert.ok(tools.some(tool => tool.name === "plan_tour" && tool.status === "done"), "plan_tour did not complete");
  assert.equal(preview?.mode, mode);
  const plan = preview.plan;
  assert.ok(plan?.stops.length);
  assert.equal(plan.minutes, minutes);
  assert.ok(plan.total_minutes <= minutes);
  assert.equal(plan.total_minutes, plan.stops.reduce((total, stop) => total + stop.duration_min, 0));
  const summary = `共 ${plan.stops.length} 站，预计 ${plan.total_minutes} 分钟`;
  assert.ok(done.content.includes(summary), `route summary did not report “${summary}”: ${done.content}`);
  const card = dialog.getByRole("region", { name: "路线预览" }).last();
  await card.getByRole("button", { name: mode === "start" ? "开始参观" : "应用调整" }).waitFor();
  assert.equal(await card.getByRole("listitem").count(), plan.stops.length);
  await card.getByText(`预计 ${plan.total_minutes} 分钟`, { exact: false }).waitFor();
  for (const stop of plan.stops) {
    assert.ok(stop.garment_id > 0 && stop.annotation_id > 0 && stop.reason);
    const annotations = await page.request.get(`${origin}/api/garments/${stop.garment_id}/annotations`);
    assert.ok(annotations.ok());
    const { data } = await annotations.json();
    assert.ok(data.some(annotation => annotation.id === stop.annotation_id && annotation.title === stop.annotation_title));
  }
  return { card, plan };
}

async function showTool() {
  await toolExpander.last().click();
  await dialog.getByText(/已核对 \d+ 个馆藏站点/).last().waitFor();
}

async function checkStop(stop) {
  await page.waitForURL(url => url.pathname === `/detail/${stop.garment_id}`
    && url.searchParams.get("annotation") === String(stop.annotation_id));
  await page.getByText(`${stop.name} · ${stop.annotation_title}`, { exact: true }).first().waitFor();
  await page.getByRole("button", { name: stop.annotation_title, exact: true, pressed: true }).waitFor();
}

try {
  const status = await page.request.get(`${origin}/api/ai/status`);
  const { data } = await status.json();
  assert.ok(status.ok() && data?.configured, "AI 导览当前不可用");
  if (!data.mock_mode) {
    assert.ok(values["allow-live"], "真实百炼验收需要 --allow-live");
    assert.ok(data.agent_enabled, "真实路线验收需要启用 Agent");
    report.mode = "live";
  }
  report.model = data.model;
  report.agent_enabled = data.agent_enabled;
  await page.addInitScript(() => {
    if ("speechSynthesis" in window) window.speechSynthesis.speak = () => {};
    const fetchOriginal = window.fetch.bind(window);
    window.__tourVerification = [];
    window.fetch = async (input, options) => {
      const response = await fetchOriginal(input, options);
      if (new URL(response.url, location.href).pathname === "/api/ai/chat" && response.ok) {
        const index = window.__tourVerification.length;
        window.__tourVerification.push(undefined);
        // The app cancels its reader after done. This reader preserves the full SSE.
        void response.clone().text().then(
          text => { window.__tourVerification[index] = text; },
          () => { window.__tourVerification[index] = ""; },
        );
      }
      return response;
    };
  });
  await page.route("**/api/tts/**", route => route.fulfill({ status: 204 }));
  await page.route("**/api/ai/**", async route => {
    const request = route.request();
    if (request.method() !== "GET") {
      if (!matchEndpoint(request.url(), "/api/ai/chat") || report.chat_requests >= 3) {
        await route.abort();
        return;
      }
      report.chat_requests++;
    }
    await route.continue();
  });

  await page.goto(`${origin}/explore`, { waitUntil: "domcontentloaded" });
  await page.getByRole("button", { name: "打开织语 AI 导览" }).click();
  const start = await chat("start", () => send(values.start));
  const initial = await checkPreview(start, "start", 30);
  const [first, next] = initial.plan.stops;
  assert.ok(next, "initial route needs at least two stops");
  assert.equal(await readProgress(), null, "the preview started the route before confirmation");
  await showTool();
  await initial.card.getByRole("button", { name: "开始参观" }).click();
  await checkStop(first);
  assert.equal((await readProgress()).index, 0);

  const hotspot = await chat("hotspot", () => page.getByRole("button", { name: "问此处", exact: true }).click());
  assert.equal(hotspot.request.context.garment_id, first.garment_id);
  assert.equal(hotspot.request.context.annotation_id, first.annotation_id);
  const cited = hotspot.sources.find(source => source.garment_id === first.garment_id
    && source.annotation_id === first.annotation_id && hotspot.done.sources_used.includes(source.id));
  assert.ok(cited, "the answer did not cite the current hotspot");
  await dialog.getByRole("button", { name: new RegExp(`^查看来源 ${cited.id}(?: ·|$)`) }).last().click();
  const article = sourceDrawer.getByRole("article").filter({ has: page.getByRole("heading", { name: cited.title, exact: true }) });
  await article.getByRole("button", { name: "在模型上查看" }).click();
  await sourceDrawer.waitFor({ state: "hidden" });
  await page.getByRole("button", { name: first.annotation_title, exact: true, pressed: true }).waitFor();
  await dialog.getByRole("button", { name: "关闭 AI 导览" }).click();
  await page.getByRole("button", { name: "下一站", exact: true }).click();
  await checkStop(next);
  const beforeAdjustment = await readProgress();
  assert.equal(beforeAdjustment.index, 1);

  await page.getByRole("button", { name: /问织语$/ }).click();
  const adjust = await chat("adjust", () => send(values.adjust));
  const revised = await checkPreview(adjust, "adjust", 10);
  assert.equal(adjust.request.context.tour.completed, 1);
  assert.equal(adjust.request.context.tour.stops[0].garment_id, first.garment_id);
  assert.ok(revised.plan.stops.every(stop => stop.garment_id !== first.garment_id));
  assert.deepEqual(await readProgress(), beforeAdjustment, "preview changed active route");
  await showTool();
  await revised.card.getByRole("button", { name: "应用调整" }).click();
  await checkStop(revised.plan.stops[0]);
  const afterAdjustment = await readProgress();
  assert.equal(afterAdjustment.index, 1);
  assert.deepEqual(afterAdjustment.plan.stops[0], beforeAdjustment.plan.stops[0]);
  assert.deepEqual(afterAdjustment.plan.stops.slice(1).map(stop => stop.annotation_id), revised.plan.stops.map(stop => stop.annotation_id));
  assert.equal(report.chat_requests, 3);
  report.initial_stops = initial.plan.stops.map(stop => [stop.garment_id, stop.annotation_id]);
  report.adjusted_stops = revised.plan.stops.map(stop => [stop.garment_id, stop.annotation_id]);
  report.hotspot_source = { id: cited.id, title: cited.title, annotation_id: cited.annotation_id };
  report.completed_stop_preserved = true;
  console.log(JSON.stringify({ ok: true, ...report }, null, 2));
} catch (error) {
  console.error(JSON.stringify({ ok: false, error: String(error), ...report }, null, 2));
  process.exitCode = 1;
} finally {
  await browser.close();
}
