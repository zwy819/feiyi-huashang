<template>
  <div class="flex flex-col min-h-screen">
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
