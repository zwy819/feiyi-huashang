<template>
  <Transition name="page" mode="out-in" @before-leave="disableOutgoingPage" @before-enter="scrollToTop">
    <slot />
  </Transition>
</template>

<script setup lang="ts">
function disableOutgoingPage(element: Element): void {
  element.setAttribute("inert", "");
}

function scrollToTop(): void {
  window.scrollTo({ top: 0, behavior: "instant" });
}
</script>
