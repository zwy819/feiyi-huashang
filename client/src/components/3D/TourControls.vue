<template>
  <Transition name="tour-fade">
    <div
      v-if="active"
      class="absolute inset-x-3 bottom-3 z-40 rounded-xl px-3 py-3 text-white shadow-2xl"
      style="background: rgba(36, 31, 27, 0.9); backdrop-filter: blur(16px); border: 1px solid rgba(255,255,255,0.12);"
      aria-live="polite"
    >
      <div class="on-dark flex flex-wrap items-center justify-between gap-2">
        <div class="flex min-w-0 items-center gap-2.5">
          <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-mogao-cinnabar text-xs font-semibold">
            {{ index + 1 }}
          </span>
          <div class="min-w-0">
            <p class="whitespace-nowrap text-[9px] tracking-[0.12em] text-white/45">{{ speechSupported ? '3D 语音导览' : '3D 导览' }} · {{ index + 1 }}/{{ stepCount }}</p>
            <p class="truncate text-sm font-medium">
              {{ title }}
              <span v-if="tourSpeaking" class="ml-1 inline-block h-1.5 w-1.5 animate-pulse rounded-full bg-mogao-gold align-middle" aria-label="正在讲解" />
              <span v-else-if="tourLoading" class="ml-1 align-middle text-[10px] text-white/45">语音加载中</span>
            </p>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button
            @click="emit('previous')"
            :disabled="index === 0"
            class="btn-mogao-overlay btn-sm"
          >
            上一站
          </button>
          <button
            @click="emit('next')"
            class="btn-mogao-accent btn-sm"
          >
            {{ isLastStep ? '完成' : '下一站' }}
          </button>
          <button
            v-if="speechSupported"
            @click="emit('toggleVoice')"
            :aria-label="tourVoiceEnabled ? '关闭语音讲解' : '开启语音讲解'"
            :aria-pressed="tourVoiceEnabled"
            :title="tourVoiceEnabled ? '关闭语音讲解' : '开启语音讲解'"
            class="btn-mogao-icon on-dark"
          >
            <AppIcon :name="tourVoiceEnabled ? 'volume' : 'volumeOff'" />
          </button>
          <button
            @click="emit('ask')"
            class="btn-mogao-overlay btn-sm hidden sm:inline-flex"
          >
            问织语
          </button>
          <button
            @click="emit('exit')"
            class="btn-mogao-icon on-dark"
            aria-label="退出 3D 语音导览"
          >
            <AppIcon name="close" />
          </button>
        </div>
      </div>
      <div class="mt-2 h-0.5 overflow-hidden rounded-full bg-white/15">
        <div
          class="h-full rounded-full bg-mogao-gold transition-[width] duration-200"
          :style="{ width: `${((index + 1) / stepCount) * 100}%` }"
        />
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";

defineProps<{
  active: boolean;
  title: string;
  index: number;
  stepCount: number;
  isLastStep: boolean;
  speechSupported: boolean;
  tourSpeaking: boolean;
  tourLoading: boolean;
  tourVoiceEnabled: boolean;
}>();

const emit = defineEmits<{
  previous: [];
  next: [];
  toggleVoice: [];
  ask: [];
  exit: [];
}>();
</script>
