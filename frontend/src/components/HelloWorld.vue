<template>
  <div>
    <h1>Welcome to CarbonQuest!</h1>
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

const statusInfo = {
  ownedBuildings: string[];
  notOwnedBuildings: string[];
  privateResources: Record<string, number>;
  globalResources: Record<string, number>;
}

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`)

  socket.onopen = () => {
    if (username != null) {
      socket!.send(JSON.stringify({ msgType: "join", data: username }))
    } else {
      console.log("error username not set is null in session storage")
    }
  }

  socket.onmessage = (event: MessageEvent) => {
    // TODO: här måste vi kunna urskilja på typ av meddelande
    // tar emot meddelande
    console.log(event.data)
    try {
      const data = JSON.parse(event.data)
      if (data.messageType == "statusInfo") {
        // TODO:
      }
    } catch (err) {
      console.log("fel ändra sen")// TODO:
    }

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
