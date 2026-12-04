<template>
  <div
    role="region"
    :aria-label="label"
    tabindex="0"
    class="min-w-0 overflow-x-auto focus-visible:outline focus-visible:outline-offset-[-2px] focus-visible:outline-mogao-gold-500"
  >
    <slot />
  </div>
</template>

<script setup lang="ts">
defineProps<{ label: string }>();
</script>
