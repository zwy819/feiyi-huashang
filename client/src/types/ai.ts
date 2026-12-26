import type { TourContext, TourPreview } from "@/services/tour";

export interface AiSource {
  id: string
  type: string
  title: string
  publisher?: string
  url?: string
  snippet: string
  verbatim?: boolean;
  garment_id?: number
  annotation_id?: number
}

export interface AiAction {
  type: 'highlight_annotation' | string
  garment_id?: number
  annotation_id?: number
  label: string
}

export interface AiToolEvent {
  name: string
  status: string
  summary: string
  elapsed_ms: number
}

export interface AiUsage {
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
}

export interface AiStatus {
  enabled: boolean
  configured: boolean
  mock_mode: boolean
  agent_enabled?: boolean;
  asr_enabled?: boolean;
  model: string
  knowledge_model?: string;
  embedding_model?: string
  chunks: number
  message: string
}

export interface AiCameraState {
  position: [number, number, number]
  target: [number, number, number]
  fov: number
}

export interface AiVisionAttributes {
  ethnic: string
  craft: string
  pattern: string
  dynasty: string
  keywords: string[]
  confidence: number
  description: string
  visible?: string[];
  catalog_ids?: number[] | null;
}

export interface AiVisionCandidate {
  garment_id: number
  name: string
  dynasty: string
  ethnic: string
  craft: string
  province: string
  pattern?: string;
  image_url?: string;
  model_id?: number
  score: number
  reason: string
  visible_matches?: string[];
}

export interface AiVisionResult {
  attributes: AiVisionAttributes
  candidates: AiVisionCandidate[]
  model: string
  latency_ms: number
  follow_up?: string;
  refinement?: {
    observed: string[];
    keywords?: string[];
    catalog_ids?: number[] | null;
    matches?: string[];
    previous: string;
    current: string;
  };
}

export interface AiChatContext {
  page?: string
  garment_id?: number
  annotation_id?: number
  camera?: AiCameraState
  garment_name?: string;
  annotation_title?: string;
  comparison?: {
    garment_ids: [number, number];
    annotation_ids: [number, number];
    dimension?: string;
  };
  tour?: TourContext;
}

export interface AiChatTurn {
  role: 'user' | 'assistant'
  content: string
}

export interface AiChatRequest {
  message: string
  history: AiChatTurn[]
  context: AiChatContext
}

export type AiMessageRole = 'user' | 'assistant'

export type AiChatPhase =
  | "connecting"
  | "connected"
  | "retrieving"
  | "tool-complete"
  | "generating"
  | "completed"
  | "failed"
  | "interrupted"
  | "stopped";

export interface AiMessage {
  id: string
  serverMessageId?: string
  role: AiMessageRole
  content: string
  sources: AiSource[]
  tools: AiToolEvent[]
  action?: AiAction
  tourPreview?: TourPreview;
  tourProgressKey?: string;
  comparisonKey?: string;
  phase?: AiChatPhase
  error?: string
  retryable?: boolean
  feedback?: 1 | -1
  feedbackPending?: boolean;
  feedbackFailed?: boolean;
  usage?: AiUsage
  model?: string;
  latencyMs?: number;
}

export interface AiDoneEvent {
  conversation_id: string
  message_id: string
  content: string
  usage: AiUsage
  latency_ms: number
  sources_used: string[]
}

export interface AiErrorEvent {
  code: number
  message: string
  retryable: boolean
}
