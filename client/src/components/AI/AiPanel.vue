<template>
  <AppSheet
    :open="isOpen"
    :dock-target="dockTarget"
    title="织语 AI 导览"
    :streaming="isStreaming ? 'true' : 'false'"
    :content-class="panelClasses"
    :content-style="panelStyle"
    slide
    @close="close"
    @focus-open.prevent
    @focus-close.prevent
  >
          <header class="relative shrink-0 overflow-hidden bg-mogao-lapis-900 px-4 pb-3 pt-3 text-white sm:px-5">
            <div class="relative flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <h2 class="font-serif text-base font-bold tracking-wide">织语 · AI 导览</h2>
                  <span class="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-2 py-1 text-[11px] text-mogao-leadwhite-200">
                    <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="statusDotClass" />
                    {{ statusText }}
                  </span>
                </div>
                <p class="mt-2 break-words text-sm font-medium">{{ contextLabel }}</p>
                <p v-if="context.annotation_title" class="mt-0.5 text-xs leading-relaxed text-mogao-gold-200">
                  当前讲解点 · {{ context.annotation_title }}
                </p>
              </div>
              <button
                ref="closeButton"
                class="min-h-9 min-w-9 shrink-0 rounded-full p-2 text-mogao-leadwhite-300 transition-colors hover:bg-white/10 hover:text-white"
                aria-label="关闭 AI 导览"
                @click="close"
              >
                <AppIcon name="close" />
              </button>
            </div>
          </header>

          <div
            ref="scrollEl"
            class="flex-1 space-y-5 overflow-y-auto overscroll-contain px-4 py-4"
            role="region"
            aria-label="织语问答记录"
            @scroll="onScroll"
          >
            <section v-if="messages.length === 0" class="pt-4">
              <h3 class="font-serif text-2xl font-bold text-mogao-lapis-800 mt-2 leading-snug">
                想了解哪件<br />非遗服饰？
              </h3>
              <p class="text-sm text-mogao-lapis-600 leading-relaxed mt-3">
                我会先查馆藏和资料，再回答你。每个关键结论都带来源；如果资料里没有，我会直接说没有。
              </p>

              <div class="mt-5 space-y-2">
                <button
                  v-for="suggestion in suggestions"
                  :key="suggestion"
                  class="w-full text-left rounded-xl border border-mogao-ochre-200 bg-white px-3.5 py-3 text-xs leading-relaxed text-mogao-lapis-700 hover:border-mogao-gold-400 hover:bg-mogao-gold-50/50 transition-colors"
                  @click="submitSuggestion(suggestion)"
                >
                  <span class="text-mogao-cinnabar mr-1.5">◇</span>{{ suggestion }}
                </button>
              </div>

              <p class="mt-5 text-[11px] leading-relaxed text-mogao-ochre-500">
                匿名可用，不保存完整对话；3D 模型为艺术化复原，AI 回答不作为鉴定依据。
              </p>
            </section>

            <MessageBubble
              v-for="message in messages"
              :key="message.id"
              :message="message"
              :tour-notice="tourNotices[message.id]"
              @cite="openCitation"
              @sources="openSources"
              @retry="retry"
              @feedback="feedback"
              @action="handleAction"
              @apply-tour="applyTour"
            />
          </div>

          <footer class="relative shrink-0 border-t border-mogao-ochre-200 bg-white/95 px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-3">
            <button
              v-if="messages.length && !follow"
              type="button"
              class="absolute -top-10 right-4 rounded-full border border-mogao-ochre-200 bg-white px-3 py-1.5 text-xs font-medium text-mogao-lapis-800 shadow-sm"
              @click="follow = true; scrollToBottom()"
            >回到最新回答</button>
            <div v-if="status?.asr_enabled" class="mb-2 flex flex-wrap items-center gap-2 text-xs text-mogao-ochre-700">
              <button v-if="audioSupported && audioState === 'idle'" type="button" class="btn-mogao-secondary text-xs" :disabled="isStreaming" @click="startRecording">录音提问</button>
              <button v-if="audioState === 'recording'" type="button" class="btn-mogao-primary text-xs" @click="stopRecording">停止并转写</button>
              <button v-if="audioState !== 'idle'" type="button" class="btn-mogao-secondary text-xs" @click="cancelRecording">取消录音</button>
              <span v-if="audioState === 'permission'" role="status">等待麦克风权限</span>
              <span v-if="audioState === 'transcribing'" role="status">正在转写</span>
              <span v-if="audioSupported && audioState === 'idle'">录音最长 30 秒，提交后由百炼转写</span>
              <span v-if="!audioSupported">当前浏览器无法录音，可以继续输入文字。</span>
            </div>
            <p v-if="audioError" role="alert" class="mb-2 text-xs text-mogao-cinnabar-700">{{ audioError }}</p>
            <form class="relative" @submit.prevent="submit">
              <textarea
                ref="inputRef"
                v-model="draft"
                rows="2"
                maxlength="500"
                class="w-full resize-none rounded-xl border border-mogao-ochre-300 bg-white px-3.5 py-3 pr-24 text-sm leading-relaxed text-mogao-lapis-800 placeholder:text-mogao-ochre-400 focus:border-mogao-gold-500 focus:outline-none focus:ring-2 focus:ring-mogao-gold-200"
                placeholder="问一件服饰、一种工艺，或一个地域…"
                aria-label="输入你的问题"
                @keydown.enter.exact="onEnter"
              />
              <div class="absolute right-2.5 bottom-2.5 flex items-center gap-1.5">
                <button
                  v-if="isStreaming"
                  type="button"
                  class="rounded-lg border border-mogao-ochre-300 px-2.5 py-1.5 text-[11px] text-mogao-lapis-600 hover:bg-mogao-ochre-50"
                  @click="stop"
                >停止</button>
                <button
                  v-else
                  type="submit"
                  class="rounded-lg bg-mogao-cinnabar px-3 py-1.5 text-[11px] font-medium text-white shadow-sm hover:bg-mogao-cinnabar-600 disabled:opacity-40"
                  :disabled="!draft.trim()"
                >发送</button>
              </div>
            </form>
            <div class="mt-2 flex items-center justify-between text-[10px] text-mogao-ochre-400">
              <span>AI 生成内容，请以馆藏说明与来源为准</span>
              <button class="hover:text-mogao-cinnabar" @click="clear">清空对话</button>
            </div>
          </footer>

          <SourceDrawer
            :open="drawerOpen"
            :sources="drawerSources"
            :highlight="drawerHighlight"
            @close="drawerOpen = false"
            @locate="handleAction"
          />
  </AppSheet>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type CSSProperties } from "vue";
import { useRoute, useRouter } from 'vue-router'
import MessageBubble from './MessageBubble.vue'
import SourceDrawer from './SourceDrawer.vue'
import AppSheet from "@/components/Common/AppSheet.vue";
import { useAiChat } from '@/composables/useAiChat'
import { useQuestionRecording } from "@/composables/useQuestionRecording";
import { readTourProgress, tourProgressKey, visitTourStop } from "@/services/tour";
import type { AiAction, AiMessage, AiSource } from '@/types/ai'

const props = defineProps<{ dockTarget?: HTMLElement | null; trigger?: HTMLElement | null }>();
const {
  isOpen,
  prefilledQuestion,
  messages,
  isStreaming,
  status,
  context,
  suggestions,
  close,
  ask,
  stop,
  clear,
  retry,
  feedback,
  focusAction,
} = useAiChat()

const route = useRoute()
const router = useRouter()
const draft = ref('')
const {
  audioSupported, audioState, audioError,
  start: startRecording, stop: stopRecording, cancel: cancelRecording,
} = useQuestionRecording(draft, isOpen);
watch(prefilledQuestion, value => {
  if (!value) return;
  draft.value = value;
  prefilledQuestion.value = "";
}, { immediate: true });
const inputRef = ref<HTMLTextAreaElement | null>(null)
const closeButton = ref<HTMLButtonElement | null>(null);
const scrollEl = ref<HTMLElement | null>(null)
const follow = ref(true)
let scrollPosition = 0;
const viewport = window.visualViewport;
const touchInput = window.matchMedia("(pointer: coarse)");
const panelStyle = ref<CSSProperties>();
function fitKeyboard(): void {
  const inset = viewport && touchInput.matches
    ? Math.max(0, window.innerHeight - viewport.height - viewport.offsetTop)
    : 0;
  panelStyle.value = inset > 80 && viewport ? {
    "--ai-sheet-bottom": `${inset}px`,
    "--ai-sheet-height": `${viewport.height}px`,
  } : undefined;
}
onMounted(() => {
  viewport?.addEventListener("resize", fitKeyboard);
  viewport?.addEventListener("scroll", fitKeyboard);
});
onUnmounted(() => {
  viewport?.removeEventListener("resize", fitKeyboard);
  viewport?.removeEventListener("scroll", fitKeyboard);
});
const panelClasses = computed(() => [
  "flex min-h-0 min-w-0 flex-col overflow-hidden bg-mogao-leadwhite-50",
  props.dockTarget
    ? "h-[var(--detail-ai-height)] rounded-xl border border-mogao-ochre-200 shadow-sm"
    : "absolute inset-x-0 bottom-[var(--ai-sheet-bottom,0px)] h-[min(64dvh,var(--ai-sheet-height,64dvh))] rounded-t-2xl shadow-2xl md:inset-y-0 md:left-auto md:h-full md:w-[460px] md:rounded-none",
].join(" "));

const drawerOpen = ref(false)
const drawerSources = ref<AiSource[]>([])
const drawerHighlight = ref('')
const tourNotices = ref<Record<string, string>>({});

const statusText = computed(() => {
  if (!status.value) return '连接中…'
  if (!status.value.enabled || !status.value.configured) return status.value.message;
  if (status.value.mock_mode) return '演示模式'
  return "导览可用";
})
const statusDotClass = computed(() => {
  if (!status.value) return 'bg-mogao-ochre-300'
  if (!status.value.enabled || !status.value.configured) return "bg-mogao-cinnabar-400";
  if (status.value.mock_mode) return 'bg-mogao-gold-400'
  return "bg-mogao-malachite-400";
})
const contextLabel = computed(() => {
  if (context.value.garment_name) return context.value.garment_name;
  if (context.value.page === 'detail') return '当前服饰上下文'
  if (context.value.page === 'statistics') return '馆藏统计上下文'
  return '全馆导览'
})

function onEnter(event: KeyboardEvent): void {
  if (event.isComposing || event.keyCode === 229) return;
  event.preventDefault();
  submit();
}

function submit(): void {
  const value = draft.value.trim()
  if (!value || isStreaming.value) return
  if (audioState.value !== "idle") cancelRecording();
  draft.value = ''
  if (touchInput.matches) inputRef.value?.blur();
  else inputRef.value?.focus({ preventScroll: true });
  void ask(value);
}

function submitSuggestion(value: string): void {
  if (isStreaming.value) return
  if (audioState.value !== "idle") cancelRecording();
  void ask(value)
}

function onScroll(): void {
  const el = scrollEl.value;
  if (!el) return;
  follow.value = el.scrollHeight - el.scrollTop - el.clientHeight <= 1;
}

function scrollToBottom(): void {
  void nextTick(() => {
    const el = scrollEl.value;
    if (isOpen.value && follow.value && el) el.scrollTop = el.scrollHeight;
  });
}

watch(
  () => messages.value.map(message => `${message.content.length}:${message.tools.length}:${message.phase ?? ""}`).join("|"),
  scrollToBottom,
);
watch(
  () => messages.value.length,
  () => {
    follow.value = true
    scrollToBottom()
  },
)

function openSources(message: AiMessage): void {
  drawerSources.value = message.sources
  drawerHighlight.value = ''
  drawerOpen.value = true
}

function openCitation(messageId: string, sourceId: string): void {
  const message = messages.value.find(item => item.id === messageId);
  if (!message?.sources.some(source => source.id === sourceId)) return;
  drawerSources.value = message.sources;
  drawerHighlight.value = sourceId;
  drawerOpen.value = true;
}

function handleAction(action: AiAction): void {
  if (!action.garment_id) return
  drawerOpen.value = false;
  if (action.type === 'highlight_annotation' && action.annotation_id) {
    if (route.path === `/detail/${action.garment_id}` || context.value.comparison?.garment_ids.includes(action.garment_id)) {
      focusAction(action)
      if (!props.dockTarget) close();
      return
    }
    void router.push({
      path: `/detail/${action.garment_id}`,
      query: { annotation: String(action.annotation_id) },
    })
    close()
    return
  }
  void router.push(`/detail/${action.garment_id}`)
  close()
}

function applyTour(message: AiMessage): void {
  const preview = message.tourPreview;
  if (!preview?.plan?.stops.length) return;
  const progress = readTourProgress();
  if ((progress ? tourProgressKey(progress) : undefined) !== message.tourProgressKey) {
    tourNotices.value[message.id] = "当前路线已变化，请发起新的规划。";
    return;
  }
  let plan = preview.plan;
  let index = 0;
  if (preview.mode === "adjust" && progress) {
    index = progress.index;
    const completed = progress.plan.stops.slice(0, index);
    const spent = completed.reduce((sum, stop) => sum + stop.duration_min, 0);
    plan = {
      ...plan,
      minutes: spent + plan.minutes,
      total_minutes: spent + plan.total_minutes,
      stops: [...completed, ...plan.stops.map((stop, i) => ({ ...stop, order: index + i + 1 }))],
    };
  }
  const destination = visitTourStop(plan, index);
  tourNotices.value[message.id] = preview.mode === "adjust" ? "已应用调整" : "已开始参观";
  close();
  void router.push(destination);
}

watch(isOpen, async value => {
  if (value) {
    await nextTick();
    if (scrollEl.value) scrollEl.value.scrollTop = scrollPosition;
    (touchInput.matches ? closeButton.value : inputRef.value)?.focus({ preventScroll: true });
  } else {
    scrollPosition = scrollEl.value?.scrollTop ?? 0;
    drawerOpen.value = false;
    await nextTick();
    const trigger = props.trigger;
    const target = trigger?.isConnected && trigger.getClientRects().length && !trigger.closest("[inert]")
      ? trigger
      : document.querySelector<HTMLElement>('[aria-label="打开织语 AI 导览"]');
    target?.focus({ preventScroll: true });
  }
}, { immediate: true });
</script>
