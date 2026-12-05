<template>
  <AppSheet
    :open="open"
    title="回答来源"
    :z-index="70"
    content-class="absolute inset-y-0 right-0 flex w-full max-w-md flex-col bg-mogao-leadwhite-50 shadow-2xl"
    @close="$emit('close')"
    @focus-open="focusSource"
    @focus-close="restoreFocus"
  >
          <header class="flex items-start justify-between gap-3 px-5 py-4 border-b border-mogao-ochre-200">
            <div>
              <h2 class="font-serif text-lg font-bold text-mogao-lapis-800 mt-1">回答来源</h2>
              <p class="text-xs text-mogao-ochre-500 mt-1">共 {{ sources.length }} 条 · 点击可查看原文或馆藏</p>
            </div>
            <button
              class="p-2 rounded-full text-mogao-ochre-500 hover:text-mogao-cinnabar hover:bg-mogao-cinnabar-50 transition-colors"
              aria-label="关闭来源"
              @click="$emit('close')"
            >
              <AppIcon name="close" />
            </button>
          </header>

          <div ref="sourceList" class="flex-1 overflow-y-auto px-4 py-4 space-y-3">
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
              <h3 class="font-serif text-sm font-semibold text-mogao-lapis-800 mt-2">{{ source.title }}</h3>
              <p v-if="source.publisher" class="text-[11px] text-mogao-ochre-500 mt-0.5">{{ source.publisher }}</p>
              <p class="text-xs text-mogao-lapis-600 leading-relaxed mt-2">{{ source.snippet }}</p>
              <div class="mt-2 flex flex-wrap items-center gap-3 text-xs text-mogao-cinnabar">
                <a v-if="source.url && isExternal(source.url)" :href="source.url" target="_blank" rel="noopener noreferrer">
                  打开原文 <AppIcon name="external" />
                </a>
                <RouterLink v-else-if="source.url?.startsWith('/') && !source.annotation_id" :to="source.url" @click="$emit('close')">查看馆藏 →</RouterLink>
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
