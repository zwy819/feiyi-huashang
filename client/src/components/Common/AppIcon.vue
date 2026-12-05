<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    width="1em"
    height="1em"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    class="inline-block shrink-0 align-[-0.125em]"
    aria-hidden="true"
    focusable="false"
  >
    <path :d="iconPaths[name]" />
  </svg>
</template>

<script setup lang="ts">
import { iconPaths, type IconName } from "./iconPaths";

defineProps<{ name: IconName }>();
</script>
