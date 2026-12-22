<template>
  <div class="site-layout flex flex-col min-h-screen">
    <Navbar />
    <main class="flex-1">
      <router-view v-slot="{ Component }">
        <PageTransition>
          <component :is="Component" />
        </PageTransition>
      </router-view>
    </main>
    <Footer />
    <ToastContainer />
    <AiDock />
  </div>
</template>

<script setup lang="ts">
import Navbar from './Navbar.vue'
import Footer from './Footer.vue'
import PageTransition from "./PageTransition.vue";
import ToastContainer from '@/components/Common/Toast.vue'
import AiDock from '@/components/AI/AiDock.vue'
</script>

<style>
.site-layout { --masthead-height: 76px; }
@media (max-width: 1024px) {
  .site-layout { --masthead-height: 104px; }
}
@media (max-width: 600px) {
  .site-layout { --masthead-height: 136px; }
}

.museum {
  --paper: #fcfaf7;
  --ink: #24231f;
  --red-ink: #a42e27;
  --secondary: #59554d;
  --divider: rgb(62 48 28 / 15%);
  --serif: "Noto Serif SC", "Source Han Serif SC", "Songti SC", STSong, SimSun, serif;
  --gutter: clamp(28px, 5vw, 88px);
  --ease: cubic-bezier(.22, 1, .36, 1);
  background: var(--paper);
  color: var(--ink);
  font: 15px/1.5 "Noto Sans SC", "Source Han Sans SC", "PingFang SC", "Microsoft YaHei", sans-serif;
  font-variant-numeric: tabular-nums;
}

.museum :is(button, a) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 40px;
  gap: 8px;
  transition: color .18s, background-color .18s, border-color .18s;
}

.museum :is(button, a):hover { color: var(--red-ink); }
.museum :is(button, a):focus-visible { outline: 2px solid currentColor; outline-offset: 3px; }
.museum .circle { width: 40px; height: 40px; border-radius: 50%; font-size: 18px; }
.museum .circle:hover { background: rgb(126 108 75 / 10%); }

@media (max-width: 700px) {
  .museum { --gutter: 20px; }
}
</style>
