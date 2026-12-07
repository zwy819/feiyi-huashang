<template>
  <AppSheet
    :open="open"
    title="回答来源"
    :z-index="70"
    content-class="absolute inset-x-0 bottom-0 flex h-[min(72dvh,42rem)] w-full flex-col rounded-t-2xl bg-mogao-leadwhite-50 shadow-2xl md:inset-y-0 md:left-auto md:h-full md:max-w-md md:rounded-none"
    @close="$emit('close')"
    @focus-open="focusSource"
    @focus-close="restoreFocus"
  >
          <header class="flex items-start justify-between gap-3 px-5 py-4 border-b border-mogao-ochre-200">
            <div>
              <h2 class="font-serif text-lg font-bold text-mogao-lapis-800 mt-1">回答来源</h2>
              <p class="text-xs text-mogao-lapis-600 mt-1">本条回答引用了 {{ sources.length }} 段资料</p>
            </div>
            <button
              class="p-2 rounded-full text-mogao-ochre-500 hover:text-mogao-cinnabar hover:bg-mogao-cinnabar-50 transition-colors"
              aria-label="关闭来源"
              @click="$emit('close')"
            >
              <AppIcon name="close" />
            </button>
          </header>

          <div ref="sourceList" class="flex-1 overflow-y-auto overscroll-contain px-4 py-4 pb-[max(1rem,env(safe-area-inset-bottom))] space-y-3">
            <article
              v-for="source in sources"
              :key="source.id"
              :data-selected="highlight === source.id ? '' : undefined"
              :tabindex="highlight === source.id ? -1 : undefined"
              class="block scroll-mt-4 rounded-lg border p-3.5 transition-colors"
              :class="highlight === source.id
                ? 'border-mogao-cinnabar bg-mogao-cinnabar-50/60'
                : 'border-mogao-ochre-200 bg-white hover:border-mogao-gold-400'"
            >
              <div class="flex items-center gap-2">
                <span class="inline-flex items-center justify-center min-w-8 h-6 px-1.5 rounded bg-mogao-lapis-800 text-white text-[11px] font-semibold">
                  {{ source.id }}
                </span>
                <span class="text-[11px] px-2 py-0.5 rounded-full bg-mogao-ochre-100 text-mogao-ochre-700">{{ source.type }}</span>
              </div>
              <blockquote v-if="source.verbatim" class="mt-3 border-l-2 border-mogao-gold-400 pl-3">
                <p class="text-xs font-medium text-mogao-lapis-700">{{ source.type }}摘录</p>
                <p class="mt-1 text-sm leading-relaxed text-mogao-lapis-800">{{ source.snippet }}</p>
              </blockquote>
              <p v-else class="mt-3 text-sm leading-relaxed text-mogao-lapis-800">{{ source.snippet }}</p>
              <h3 class="mt-3 font-serif text-sm font-semibold text-mogao-lapis-800">{{ source.title }}</h3>
              <p v-if="source.publisher" class="mt-0.5 text-xs text-mogao-lapis-600">{{ source.type === "项目整理" ? "整理依据：" : "" }}{{ source.publisher }}</p>
              <div class="mt-2 flex flex-wrap items-center gap-3 text-xs text-mogao-cinnabar">
                <a v-if="source.url && isExternal(source.url)" :href="source.url" target="_blank" rel="noopener noreferrer">
                  {{ source.type === "项目整理" ? "核对整理依据" : "打开原文" }} <AppIcon name="external" />
                </a>
                <RouterLink v-else-if="source.url?.startsWith('/') && !source.annotation_id" :to="source.url" @click="$emit('close')">
                  {{ source.type === "统计" ? "查看馆藏统计" : "查看馆藏" }} →
                </RouterLink>
                <button
                  v-if="source.garment_id && source.annotation_id"
                  type="button"
                  class="btn-mogao-secondary text-xs"
                  @click="$emit('locate', { type: 'highlight_annotation', garment_id: source.garment_id, annotation_id: source.annotation_id, label: source.title })"
                >在模型上查看</button>
              </div>
            </article>
          </div>
  </AppSheet>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { ref, watch } from "vue";
import AppSheet from "@/components/Common/AppSheet.vue";
import type { AiAction, AiSource } from "@/types/ai";

const props = defineProps<{
  open: boolean
  sources: AiSource[]
  highlight?: string
}>()

defineEmits<{ close: []; locate: [action: AiAction] }>();
const sourceList = ref<HTMLElement | null>(null);
let trigger: HTMLElement | null = null;
watch(() => props.open, open => {
  if (open) trigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
});

function focusSource(event: Event): void {
  const selected = sourceList.value?.querySelector<HTMLElement>("[data-selected]");
  if (!selected) return;
  event.preventDefault();
  selected.scrollIntoView({ block: "start", behavior: "instant" });
  selected.focus({ preventScroll: true });
}

function restoreFocus(event: Event): void {
  event.preventDefault();
  if (trigger?.isConnected) trigger.focus({ preventScroll: true });
}

function isExternal(url: string): boolean {
  return /^https?:\/\//i.test(url)
}
</script>
