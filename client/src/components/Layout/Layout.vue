<template>
  <div class="flex flex-col min-h-screen">
    <Navbar />
    <main class="relative flex-1">
      <router-view v-slot="{ Component }">
        <Transition name="page" @before-leave="element => element.setAttribute('inert', '')">
          <component :is="Component" />
        </Transition>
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
import ToastContainer from '@/components/Common/Toast.vue'
import AiDock from '@/components/AI/AiDock.vue'
</script>
