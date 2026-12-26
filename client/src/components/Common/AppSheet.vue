<template>
  <DialogRoot :open="open" :modal="!dockTarget" @update:open="setOpen">
    <Teleport :to="dockTarget ?? 'body'">
      <div
        v-if="open || slide"
        :class="dockTarget ? 'h-full min-w-0' : ['fixed inset-0', { 'pointer-events-none overflow-clip': slide }]"
        :style="dockTarget ? undefined : { zIndex }"
      >
        <DialogOverlay
          v-if="!dockTarget"
          class="absolute inset-0 bg-mogao-lapis-900/30"
          :class="{ 'backdrop-blur-[2px]': !plainBackdrop, 'sheet-slide-overlay': slide }"
        />
        <DialogContent
          as-child
          :aria-describedby="undefined"
          @open-auto-focus="event => $emit('focus-open', event)"
          @close-auto-focus="event => $emit('focus-close', event)"
          @interact-outside="onInteractOutside"
        >
          <section
            :class="[contentClass, { 'sheet-slide-panel': slide, 'sheet-slide-panel-docked': slide && dockTarget }]"
            :style="contentStyle"
            :data-streaming="streaming"
            :inert="slide && !open"
          >
            <DialogTitle class="sr-only">{{ title }}</DialogTitle>
            <slot />
          </section>
        </DialogContent>
      </div>
    </Teleport>
  </DialogRoot>
</template>

<script setup lang="ts">
import { DialogContent, DialogOverlay, DialogRoot, DialogTitle } from "reka-ui";
import type { CSSProperties } from "vue";

const props = withDefaults(defineProps<{
  open: boolean;
  title: string;
  contentClass: string;
  contentStyle?: CSSProperties;
  slide?: boolean;
  plainBackdrop?: boolean;
  dockTarget?: HTMLElement | null;
  zIndex?: number;
  streaming?: "true" | "false";
}>(), { zIndex: 60 });
const emit = defineEmits<{
  close: [];
  "focus-open": [event: Event];
  "focus-close": [event: Event];
}>();

function setOpen(value: boolean): void {
  if (!value) emit("close");
}

function onInteractOutside(event: Event): void {
  if (props.dockTarget) event.preventDefault();
}
</script>

<style scoped>
.sheet-slide-panel {
  --sheet-x: 0%;
  --sheet-y: 100%;
  pointer-events: auto;
}

@media (min-width: 768px) {
  .sheet-slide-panel {
    --sheet-x: 100%;
    --sheet-y: 0%;
  }
}

.sheet-slide-panel-docked {
  --sheet-x: 1rem;
  --sheet-y: 0%;
}

.sheet-slide-panel[data-state="open"] {
  animation: sheet-slide-in 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

.sheet-slide-panel[data-state="closed"] {
  animation: sheet-slide-out 220ms cubic-bezier(0.55, 0, 0.8, 0.45) both;
}

.sheet-slide-overlay[data-state="open"] {
  animation: sheet-fade-in 240ms ease-out both;
}

.sheet-slide-overlay[data-state="closed"] {
  animation: sheet-fade-out 220ms ease-in both;
}

@keyframes sheet-slide-in {
  from { transform: translate(var(--sheet-x), var(--sheet-y)); opacity: 0; }
  to { transform: translate(0, 0); opacity: 1; }
}

@keyframes sheet-slide-out {
  from { transform: translate(0, 0); opacity: 1; }
  to { transform: translate(var(--sheet-x), var(--sheet-y)); opacity: 0; }
}

@keyframes sheet-fade-in {
  from { opacity: 0; }
  to { opacity: 1; }
}

@keyframes sheet-fade-out {
  from { opacity: 1; }
  to { opacity: 0; }
}
</style>
