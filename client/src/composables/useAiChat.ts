import { computed, ref, shallowRef } from "vue";
import { aiAPI, AiRequestError } from "@/services/ai";
import { readTourProgress, tourContext, tourProgressKey } from "@/services/tour";
import type {
  AiAction,
  AiChatContext,
  AiChatRequest,
  AiChatTurn,
  AiMessage,
  AiStatus,
} from '@/types/ai'

const messages = ref<AiMessage[]>([])
const isOpen = ref(false)
const prefilledQuestion = ref("");
const isStreaming = ref(false)
const status = ref<AiStatus | null>(null)
const context = ref<AiChatContext>({ page: 'home' })
function contextScopeKey(value: AiChatContext): string {
  if (value.comparison) return `compare:${value.comparison.garment_ids.join("/")}`;
  return `${value.page ?? "home"}:${value.garment_id ?? 0}`;
}

const comparisonKey = computed(() => contextScopeKey(context.value));
const visibleMessages = computed(() => messages.value.filter(message => message.comparisonKey === comparisonKey.value));
const detailPanel = shallowRef<HTMLElement | null>(null);
const homePrompt = shallowRef<HTMLElement | null>(null);
const activeAction = ref<AiAction | null>(null)
const actionTick = ref(0)

let activeRequest: { id: string; abort: AbortController } | null = null;
const requests = new Map<string, { request: AiChatRequest; routeKey?: string }>();
let statusPromise: Promise<void> | null = null
let getDetailContext: (() => AiChatContext | undefined) | undefined;

function ensureStatus(): Promise<void> {
  if (statusPromise) return statusPromise
  statusPromise = aiAPI
    .getStatus()
    .then((value) => {
      status.value = value
    })
    .catch(() => {
      status.value = {
        enabled: false,
        configured: false,
        mock_mode: false,
        model: '',
        chunks: 0,
        message: "暂时无法获取导览状态",
      }
    })
    .finally(() => {
      statusPromise = null
    })
  return statusPromise
}

function open(nextContext?: AiChatContext): void {
  if (nextContext) setContext(nextContext)
  isOpen.value = true
  void ensureStatus()
}

function close(): void {
  isOpen.value = false
}

function setContext(nextContext: AiChatContext): void {
  if (comparisonKey.value !== contextScopeKey(nextContext)) stop();
  context.value = { ...nextContext }
}

function setDetailContextProvider(provider?: () => AiChatContext | undefined): void {
  getDetailContext = provider;
}

function makeMessage(role: AiMessage['role'], content: string): AiMessage {
  return {
    id: `${role}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    role,
    comparisonKey: comparisonKey.value,
    content,
    sources: [],
    tools: [],
    phase: role === "assistant" ? "connecting" : undefined,
  }
}

function historyForRequest(): AiChatTurn[] {
  const maxTurns = 8;
  const maxMessageLength = 1200;
  let remainingCharacters = 5000;
  const turns: [AiChatTurn, AiChatTurn][] = [];
  const conversation = visibleMessages.value;
  for (let index = conversation.length - 1; index > 0 && turns.length < maxTurns; index -= 2) {
    const answer = conversation[index];
    const question = conversation[index - 1];
    if (answer.phase !== "completed") continue;

    const questionContent = Array.from(question.content.trim()).slice(0, maxMessageLength);
    const answerContent = Array.from(answer.content.trim()).slice(0, maxMessageLength);
    if (!questionContent.length || !answerContent.length) continue;
    const turnLength = questionContent.length + answerContent.length;
    if (turnLength > remainingCharacters) break;
    turns.push([
      { role: "user", content: questionContent.join("") },
      { role: "assistant", content: answerContent.join("") },
    ]);
    remainingCharacters -= turnLength;
  }
  return turns.reverse().flat();
}

async function ask(text: string): Promise<void> {
  const question = text.trim();
  if (!question || activeRequest) return;
  const progress = readTourProgress();
  const currentContext = context.value.page === "detail" ? getDetailContext?.() ?? context.value : context.value;
  const request = {
    message: question,
    history: historyForRequest(),
    context: JSON.parse(JSON.stringify({
      ...currentContext,
      ...(progress ? { tour: tourContext(progress) } : {}),
    })) as AiChatContext,
  };
  messages.value.push(makeMessage("user", question), makeMessage("assistant", ""));
  await runRequest(request, messages.value[messages.value.length - 1], progress ? tourProgressKey(progress) : undefined);
}

async function runRequest(request: AiChatRequest, current: AiMessage, routeKey?: string): Promise<void> {
  const id = current.id;
  const abort = new AbortController();
  activeRequest = { id, abort };
  requests.set(id, { request, routeKey });
  isStreaming.value = true;
  isOpen.value = true;
  if (!status.value?.enabled || !status.value.configured) void ensureStatus();
  const isCurrent = () => activeRequest?.id === id;
  try {
    await aiAPI.streamChat(
      request,
      {
        onMeta: data => {
          if (!isCurrent()) return;
          current.phase = "connected";
          if (typeof data.message_id === "string") current.serverMessageId = data.message_id;
          if (typeof data.model === "string") current.model = data.model;
        },
        onSources: sources => {
          if (!isCurrent()) return;
          current.sources = sources;
          if (current.phase === "connected") current.phase = "retrieving";
        },
        onTool: tool => {
          if (!isCurrent()) return;
          current.tools = [...current.tools, tool];
          if (current.phase !== "generating") {
            current.phase = tool.status === "done" ? "tool-complete" : "retrieving";
          }
        },
        onDelta: delta => {
          if (!isCurrent() || !delta) return;
          current.content += delta;
          current.phase = "generating";
        },
        onAction: raw => {
          if (!isCurrent()) return;
          const action = raw as unknown as AiAction;
          if (action && typeof action.label === "string") current.action = action;
        },
        onTourPlan: preview => {
          if (!isCurrent()) return;
          current.tourPreview = preview;
          current.tourProgressKey = routeKey;
        },
        onDone: done => {
          if (!isCurrent()) return;
          current.content = done.content;
          current.serverMessageId = done.message_id;
          current.usage = done.usage;
          current.latencyMs = done.latency_ms;
          if (Array.isArray(done.sources_used)) {
            current.sources = current.sources.filter(source => done.sources_used.includes(source.id));
          }
          current.phase = "completed";
          requests.delete(id);
        },
        onError: failure => {
          if (!isCurrent()) return;
          current.error = failure.message;
          current.retryable = failure.retryable;
          current.phase = "failed";
          if (!current.retryable) requests.delete(id);
        },
      },
      abort.signal,
    );
  } catch (reason) {
    if (!isCurrent()) return;
    if (reason instanceof AiRequestError) {
      current.error = reason.message;
      current.retryable = reason.retryable;
      current.phase = "failed";
      if (!current.retryable) requests.delete(id);
    } else {
      current.error = "AI 导览连接中断，请重试";
      current.retryable = true;
      current.phase = "interrupted";
    }
  } finally {
    if (isCurrent()) {
      isStreaming.value = false;
      activeRequest = null;
    }
  }
}

function stop(): void {
  if (!activeRequest) return;
  const { id, abort } = activeRequest;
  activeRequest = null;
  const current = messages.value.find(message => message.id === id);
  if (current) current.phase = "stopped";
  abort.abort();
  isStreaming.value = false;
}

function clear(): void {
  if (isStreaming.value) stop()
  for (const message of visibleMessages.value) requests.delete(message.id);
  messages.value = messages.value.filter(message => message.comparisonKey !== comparisonKey.value);
  activeAction.value = null
}

async function retry(messageId: string): Promise<void> {
  if (activeRequest) return;
  const previous = requests.get(messageId);
  const index = messages.value.findIndex(message => message.id === messageId);
  if (!previous || index < 0) return;
  requests.delete(messageId);
  messages.value[index] = makeMessage("assistant", "");
  await runRequest(previous.request, messages.value[index], previous.routeKey);
}

async function feedback(message: AiMessage, rating: 1 | -1): Promise<void> {
  if (message.phase !== "completed" || !message.content.trim() || !message.serverMessageId
    || message.feedback || message.feedbackPending) return;
  message.feedbackPending = true;
  message.feedbackFailed = false;
  try {
    await aiAPI.feedback(message.serverMessageId, rating);
    message.feedback = rating;
  } catch {
    message.feedbackFailed = true;
  } finally {
    message.feedbackPending = false;
  }
}

function focusAction(action: AiAction): void {
  activeAction.value = action
  actionTick.value += 1
}

const suggestions = computed<string[]>(() => {
  if (context.value.comparison) {
    return ["这两件的用料一样吗？", "分别用了什么工艺？", "两侧热点的纹样有什么不同？"];
  }
  if (context.value.page === 'detail') {
    const adjusting = context.value.page === "detail" && context.value.garment_id && readTourProgress();
    return [
      ...(adjusting ? ["还剩 10 分钟，剩下想优先看蜡染，请调整路线。"] : []),
      '这件服饰最特别的工艺是什么？',
      '它在 3D 模型中有哪些讲解点？',
      '推荐几件相似馆藏',
    ]
  }
  if (context.value.page === 'statistics') {
    return ['哪个省的馆藏最多？', '哪个民族的服饰最多？', '这些分布数据说明了什么？']
  }
  return [
    "我有 30 分钟，想看蜡染和银饰，请规划参观路线。",
    '想找一件适合秋天婚礼、有刺绣元素的传统服饰',
    '苗族百褶裙的裙褶为什么要压这么多道？',
    '哪个省的馆藏最多？',
  ]
})

export function useAiChat() {
  return {
    messages: visibleMessages,
    isOpen,
    prefilledQuestion,
    isStreaming,
    status,
    context,
    detailPanel,
    homePrompt,
    activeAction,
    actionTick,
    suggestions,
    open,
    close,
    setContext,
    setDetailContextProvider,
    ask,
    stop,
    clear,
    retry,
    feedback,
    focusAction,
  }
}
