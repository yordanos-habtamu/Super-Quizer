<template>
  <ToastContainer />
  <ChallengeModal />
  <router-view />
</template>

<script setup>
import ToastContainer from './components/ToastContainer.vue'
import ChallengeModal from './components/ChallengeModal.vue'
</script>
