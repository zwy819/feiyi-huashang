<template>
  <div :class="message.role === 'user' ? 'flex justify-end' : 'flex justify-start'">
    <div
      v-if="message.role === 'user'"
      class="max-w-[88%] [overflow-wrap:anywhere] rounded-2xl rounded-br-sm bg-mogao-lapis-800 text-mogao-leadwhite-50 px-4 py-3 text-sm leading-relaxed shadow-sm"
    >
      {{ message.content }}
    </div>

    <article v-else class="w-full max-w-[94%]">
      <div class="flex items-center gap-2 mb-2">
        <span class="w-6 h-6 rounded-full bg-mogao-cinnabar text-white text-[11px] flex items-center justify-center font-serif">织</span>
        <span class="text-xs font-semibold text-mogao-lapis-700">织语</span>
        <span v-if="message.phase" role="status" class="text-[11px] text-mogao-ochre-600">
          {{ phaseLabels[message.phase] }}
        </span>
      </div>

      <div class="rounded-2xl rounded-tl-sm border border-mogao-ochre-200 bg-white px-4 py-3 shadow-sm">
        <div v-if="!message.content && pending" aria-hidden="true" class="flex items-center gap-2 py-1">
          <span class="flex gap-1">
            <i class="w-1.5 h-1.5 rounded-full bg-mogao-gold-500 animate-bounce [animation-delay:-0.2s]" />
            <i class="w-1.5 h-1.5 rounded-full bg-mogao-gold-500 animate-bounce [animation-delay:-0.1s]" />
            <i class="w-1.5 h-1.5 rounded-full bg-mogao-gold-500 animate-bounce" />
          </span>
        </div>

        <div
          v-if="message.content"
          class="ai-markdown [overflow-wrap:anywhere] text-sm leading-relaxed text-mogao-lapis-700"
          @click="onContentClick"
          v-html="rendered"
        />
        <span v-if="pending && message.content" aria-hidden="true" class="inline-block w-1.5 h-4 ml-1 align-text-bottom bg-mogao-cinnabar animate-pulse" />

        <ToolTrace :tools="message.tools" />

        <div v-if="message.error || message.phase === 'stopped'" class="mt-3 rounded-md border border-mogao-cinnabar-200 bg-mogao-cinnabar-50 px-3 py-2 text-xs text-mogao-cinnabar-700">
          {{ message.error }}
          <button
            v-if="message.retryable || message.phase === 'stopped'"
            class="underline font-medium"
            :class="{ 'ml-2': message.error }"
            @click="$emit('retry', message.id)"
          >重试</button>
        </div>

        <div v-if="message.phase === 'completed' && message.action" class="mt-3">
          <button
            class="inline-flex items-center gap-2 rounded-lg border border-mogao-gold-400 bg-mogao-gold-50 px-3 py-2 text-xs font-medium text-mogao-lapis-800 hover:bg-mogao-gold-100 transition-colors"
            @click="$emit('action', message.action)"
          >
            <AppIcon name="mapPin" class="text-sm text-mogao-cinnabar" />
            {{ message.action.label }}
            <AppIcon name="arrowRight" class="text-sm" />
          </button>
        </div>

        <TourPreviewCard
          v-if="message.phase === 'completed' && message.tourPreview"
          :preview="message.tourPreview"
          :notice="tourNotice"
          @apply="$emit('apply-tour', message)"
        />

        <div v-if="message.sources.length || message.usage || canRate" class="mt-3 flex flex-wrap items-center gap-2 border-t border-mogao-ochre-100 pt-2.5">
          <button
            v-if="message.sources.length"
            class="inline-flex items-center gap-1 rounded-full bg-mogao-ochre-50 px-2.5 py-1 text-[11px] text-mogao-lapis-600 hover:bg-mogao-ochre-100"
            @click="$emit('sources', message)"
          >
            来源 {{ message.sources.length }}
            <AppIcon name="external" class="text-xs" />
          </button>
          <template v-if="canRate">
            <span class="flex-1" />
            <span v-if="message.feedbackPending || message.feedback" role="status" class="text-[11px] text-mogao-lapis-600">
              {{ message.feedbackPending ? "正在保存反馈…" : "反馈已保存" }}
            </span>
            <button
              type="button"
              class="p-1.5 rounded-full transition-colors disabled:cursor-default"
              :class="message.feedback === 1 ? 'text-mogao-malachite-600 bg-mogao-malachite-50' : 'text-mogao-ochre-400 enabled:hover:text-mogao-malachite-600'"
              aria-label="回答有帮助"
              :aria-pressed="message.feedback === 1"
              :disabled="message.feedbackPending || !!message.feedback"
              @click="$emit('feedback', message, 1)"
            >
              <AppIcon name="thumbUp" class="text-base" />
            </button>
            <button
              type="button"
              class="p-1.5 rounded-full transition-colors disabled:cursor-default"
              :class="message.feedback === -1 ? 'text-mogao-cinnabar bg-mogao-cinnabar-50' : 'text-mogao-ochre-400 enabled:hover:text-mogao-cinnabar'"
              aria-label="回答没帮助"
              :aria-pressed="message.feedback === -1"
              :disabled="message.feedbackPending || !!message.feedback"
              @click="$emit('feedback', message, -1)"
            >
              <AppIcon name="thumbDown" class="text-base" />
            </button>
            <p v-if="message.feedbackFailed" role="alert" class="w-full text-right text-xs text-mogao-cinnabar-700">反馈未保存，请重试。</p>
          </template>
        </div>
        <details v-if="message.usage" class="mt-2 text-xs text-mogao-lapis-600">
          <summary class="w-fit cursor-pointer rounded px-1 py-1">运行详情</summary>
          <dl class="mt-1 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 px-1">
            <template v-if="message.usage.total_tokens > 0 && message.model">
              <dt>模型</dt><dd>{{ message.model }}</dd>
            </template>
            <dt>用量</dt><dd>{{ message.usage.total_tokens }} Token</dd>
            <template v-if="typeof message.latencyMs === 'number'">
              <dt>耗时</dt><dd>{{ (message.latencyMs / 1000).toFixed(2) }} 秒</dd>
            </template>
          </dl>
        </details>
      </div>
    </article>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { computed } from 'vue'
import ToolTrace from './ToolTrace.vue'
import TourPreviewCard from "./TourPreviewCard.vue";
import { renderAiMarkdown } from '@/utils/markdown'
import type { AiChatPhase, AiMessage } from "@/types/ai";

const props = defineProps<{ message: AiMessage; tourNotice?: string }>();

const emit = defineEmits<{
  (e: 'cite', messageId: string, sourceId: string): void
  (e: 'sources', message: AiMessage): void
  (e: 'retry', messageId: string): void
  (e: 'feedback', message: AiMessage, rating: 1 | -1): void
  (e: 'action', action: NonNullable<AiMessage['action']>): void
  (e: "apply-tour", message: AiMessage): void;
}>()

const citationTitles = computed(() => {
  const excerpts = props.message.sources.filter(source => source.verbatim);
  const showTitles = new Set(excerpts.map(source => source.title)).size > 1;
  return new Map(props.message.sources.map(source => [source.id, showTitles && source.verbatim ? source.title : ""]));
});
const rendered = computed(() => renderAiMarkdown(props.message.content, citationTitles.value));
const canRate = computed(() =>
  props.message.phase === "completed" && !!props.message.serverMessageId && !!props.message.content.trim(),
);
const phaseLabels: Record<AiChatPhase, string> = {
  connecting: "正在连接",
  connected: "已连接",
  retrieving: "正在检索",
  "tool-complete": "已查阅馆藏和资料",
  generating: "正在生成",
  completed: "已完成",
  failed: "请求失败",
  interrupted: "连接中断",
  stopped: "已停止",
};
const pending = computed(() =>
  ["connecting", "connected", "retrieving", "tool-complete", "generating"].some(phase => phase === props.message.phase),
);

function onContentClick(event: MouseEvent): void {
  const target = event.target as HTMLElement | null
  const cite = target?.closest<HTMLElement>('[data-cite]')
  if (cite?.dataset.cite) {
    emit("cite", props.message.id, cite.dataset.cite);
  }
}
</script>

<style scoped>
.ai-markdown :deep(p) {
  margin: 0.35rem 0;
}
.ai-markdown :deep(p:first-child) {
  margin-top: 0;
}
.ai-markdown :deep(p:last-child) {
  margin-bottom: 0;
}
.ai-markdown :deep(h3) {
  margin: 0.8rem 0 0.35rem;
  font-family: var(--font-serif, serif);
  font-size: 0.95rem;
  font-weight: 700;
  color: #2e4a7a;
}
.ai-markdown :deep(ul),
.ai-markdown :deep(ol) {
  margin: 0.4rem 0;
  padding-left: 1.15rem;
}
.ai-markdown :deep(ul) {
  list-style: disc;
}
.ai-markdown :deep(ol) {
  list-style: decimal;
}
.ai-markdown :deep(li) {
  margin: 0.2rem 0;
}
.ai-markdown :deep(strong) {
  color: #8a2f28;
  font-weight: 600;
}
.ai-markdown :deep(code) {
  border-radius: 3px;
  background: #f5efe6;
  padding: 0.05rem 0.25rem;
  font-size: 0.85em;
}
.ai-markdown :deep(.ai-cite) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 1.35rem;
  min-height: 1.35rem;
  max-width: 100%;
  margin: 0 0.12rem;
  padding: 0 0.22rem;
  border-radius: 999px;
  background: #f5e8d8;
  border: 1px solid #d9b98b;
  color: #8a5a1f;
  font-size: 0.65rem;
  font-weight: 700;
  line-height: 1.25;
  overflow-wrap: anywhere;
  vertical-align: 0.12rem;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}
.ai-markdown :deep(.ai-cite:hover) {
  background: #c43a31;
  border-color: #c43a31;
  color: #fff;
}
</style>
