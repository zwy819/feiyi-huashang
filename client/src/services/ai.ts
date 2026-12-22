import axios from "axios";
import type {
  AiChatRequest,
  AiDoneEvent,
  AiErrorEvent,
  AiSource,
  AiStatus,
  AiToolEvent,
  AiVisionResult,
} from '@/types/ai'
import type { TourPreview } from "@/services/tour";

export class AiRequestError extends Error {
  code: number
  retryable: boolean

  constructor(message: string, code = 0, retryable = true) {
    super(message)
    this.name = 'AiRequestError'
    this.code = code
    this.retryable = retryable
  }
}

export interface AiStreamHandlers {
  onMeta?: (data: Record<string, unknown>) => void
  onSources?: (sources: AiSource[]) => void
  onTool?: (tool: AiToolEvent) => void
  onDelta?: (text: string) => void
  onAction?: (action: Record<string, unknown>) => void
  onTourPlan?: (preview: TourPreview) => void;
  onDone?: (data: AiDoneEvent) => void
  onError?: (data: AiErrorEvent) => void
}

async function parseError(response: Response): Promise<AiRequestError> {
  try {
    const payload = await response.json()
    return new AiRequestError(
      payload?.message || `AI 请求失败（${response.status}）`,
      Number(payload?.code) || response.status,
      response.status >= 500,
    )
  } catch {
    return new AiRequestError(`AI 请求失败（${response.status}）`, response.status, response.status >= 500)
  }
}

export interface TryOnProgress {
  phase: "uploading" | "generating" | "receiving";
  percent?: number;
}

export const aiAPI = {
  async tryOn(
    garmentId: number,
    photo: Blob,
    signal: AbortSignal,
    onProgress: (progress: TryOnProgress) => void,
  ): Promise<Blob> {
    const { data: image, status } = await axios.post<Blob>(`/api/garments/${garmentId}/try-on`, photo, {
      headers: { "Content-Type": "image/jpeg", Accept: "image/png" },
      signal,
      responseType: "blob",
      validateStatus: () => true,
      onUploadProgress({ loaded }) {
        if (loaded >= photo.size) {
          onProgress({ phase: "generating" });
        } else {
          onProgress({ phase: "uploading", percent: Math.floor(loaded / photo.size * 100) });
        }
      },
      onDownloadProgress({ progress }) {
        onProgress({ phase: "receiving", percent: progress === undefined ? undefined : Math.floor(progress * 100) });
      },
    });
    if (status < 200 || status >= 300) throw await parseError(new Response(image, { status }));
    if (image.type !== "image/png" || !image.size) {
      throw new AiRequestError("试衣服务未返回照片，请稍后再试");
    }
    return image;
  },

  async getStatus(): Promise<AiStatus> {
    const response = await fetch("/api/ai/status", {
      headers: { Accept: "application/json" },
      signal: AbortSignal.timeout(5000),
    });
    if (!response.ok) throw await parseError(response)
    const payload = await response.json()
    return payload.data as AiStatus
  },

  async streamChat(
    request: AiChatRequest,
    handlers: AiStreamHandlers,
    signal?: AbortSignal,
  ): Promise<void> {
    const response = await fetch('/api/ai/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
      body: JSON.stringify(request),
      signal,
    })
    if (!response.ok) throw await parseError(response)
    if (!response.body) throw new AiRequestError('浏览器未收到流式响应', 50201, true)

    const reader = response.body.getReader()
    const decoder = new TextDecoder('utf-8')
    let buffer = ''

    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        let separator = /\r?\n\r?\n/.exec(buffer);
        while (separator) {
          const block = buffer.slice(0, separator.index);
          buffer = buffer.slice(separator.index + separator[0].length);
          if (dispatchEventBlock(block, handlers)) return;
          separator = /\r?\n\r?\n/.exec(buffer);
        }
      }
      buffer += decoder.decode();
      if (buffer.trim() && dispatchEventBlock(buffer, handlers)) return;
      throw new AiStreamInterruptedError();
    } finally {
      void reader.cancel().catch(() => {});
      reader.releaseLock();
    }
  },

  async compareGarments(question: string, garmentIds: number[], signal: AbortSignal): Promise<ComparisonRow[]> {
    const response = await fetch("/api/ai/compare", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ question, garment_ids: garmentIds }),
      signal,
    });
    if (!response.ok) throw await parseError(response);
    const payload = await response.json();
    return payload.data;
  },

  async feedback(messageID: string, rating: 1 | -1, reason = ''): Promise<void> {
    const response = await fetch('/api/ai/feedback', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message_id: messageID, rating, reason }),
    })
    if (!response.ok) throw await parseError(response)
  },

  async visionSearch(image: string, signal?: AbortSignal, original?: AiVisionResult["attributes"]): Promise<AiVisionResult> {
    const response = await fetch('/api/ai/vision-search', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ image, original }),
      signal,
    })
    if (!response.ok) throw await parseError(response)
    const payload = await response.json()
    return payload.data as AiVisionResult
  },

  async transcribe(audio: Blob, signal: AbortSignal): Promise<string> {
    const response = await fetch("/api/ai/transcribe", {
      method: "POST",
      headers: { "Content-Type": "audio/wav" },
      body: audio,
      signal,
    });
    if (!response.ok) throw await parseError(response);
    const payload = await response.json();
    return payload.data.text;
  },
}

interface ComparisonEvidence {
  garment_id: number;
  annotation_id?: number;
  title: string;
  excerpt: string;
}

export interface ComparisonRow {
  dimension: string;
  evidence: [ComparisonEvidence | null, ComparisonEvidence | null];
}

export class AiStreamInterruptedError extends Error {
  constructor() {
    super("AI 导览连接中断，请重试");
  }
}

function dispatchEventBlock(block: string, handlers: AiStreamHandlers): boolean {
  let event = 'message'
  const dataLines: string[] = []
  for (const line of block.split(/\r?\n/)) {
    if (line.startsWith('event:')) event = line.slice(6).trim()
    else if (line.startsWith('data:')) dataLines.push(line.slice(5).trimStart())
  }
  if (dataLines.length === 0) return false;
  const raw = dataLines.join('\n')
  let data: unknown
  try {
    data = JSON.parse(raw)
  } catch {
    return false;
  }

  switch (event) {
    case 'meta':
      handlers.onMeta?.(data as Record<string, unknown>)
      break
    case 'sources':
      handlers.onSources?.(data as AiSource[])
      break
    case 'tool':
      handlers.onTool?.(data as AiToolEvent)
      break
    case 'delta':
      handlers.onDelta?.((data as { text?: string }).text || '')
      break
    case 'action':
      handlers.onAction?.(data as Record<string, unknown>)
      break
    case "tour_plan":
      handlers.onTourPlan?.(data as TourPreview);
      break;
    case 'done':
      handlers.onDone?.(data as AiDoneEvent)
      return true;
    case 'error':
      handlers.onError?.(data as AiErrorEvent)
      return true;
  }
  return false;
}
