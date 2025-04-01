<template>
  <div class="greetings">
    <h1>
      Welcome to CarbonQuest!
    </h1>
  </div>

  <div>
    <button @click="buildSawmill">Build sawmill</button>
  </div>
</template>


<script setup lang="ts">
defineProps<{
  msg: string
}>()

import { ref, onMounted, onUnmounted } from 'vue'
import { getBackendIP, getUsername } from '@/utils'

const backendIP = getBackendIP()
let socket: WebSocket | null = null
let username: string | null = getUsername()

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`)

  socket.onopen = () => {
    if (username != null) {
      socket!.send(JSON.stringify({ msgType: "join", data: username }))
    } else {
      console.log("error username not set is null in session storage")
    }
  }

  socket.onmessage = () => {
    // tar emot meddelande
  }

  socket.onclose = () => {
  }

  socket.onerror = () => {
  }
})

onUnmounted(() => {
  socket?.close()
})

const buildSawmill = () => {
  if (socket) {
    socket.send(JSON.stringify({ msgType: "build", data: "sawmill" }))
  }
}


</script>


<style scoped></style>
