<template>
  <DialogRoot :open="open" :modal="!dockTarget" @update:open="setOpen">
    <Teleport :to="dockTarget ?? 'body'">
      <div
        v-if="open"
        :class="dockTarget ? 'h-full min-w-0' : 'fixed inset-0'"
        :style="dockTarget ? undefined : { zIndex }"
      >
        <DialogOverlay v-if="!dockTarget" class="absolute inset-0 bg-mogao-lapis-900/30 backdrop-blur-[2px]" />
        <DialogContent
          as-child
          :aria-describedby="undefined"
          @open-auto-focus="event => $emit('focus-open', event)"
          @close-auto-focus="event => $emit('focus-close', event)"
          @interact-outside="onInteractOutside"
        >
          <section :class="contentClass" :data-streaming="streaming">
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

const props = withDefaults(defineProps<{
  open: boolean;
  title: string;
  contentClass: string;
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
