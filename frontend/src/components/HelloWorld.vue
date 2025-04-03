<template>
  <div>
    <h1>{{ msg }}</h1>
    <div>
      <h1>Welcome to CarbonQuest!</h1>
    </div>

    <div>
      <router-link @click="logout" to="/login">Logout</router-link>
    </div>

    <div>
      <button @click="buildSawmill">Build Sawmill</button>
    </div>

    <div v-if="status">
      <h2>Your buildings</h2>
      <ul>
        <li v-for="b in status.ownedBuildings" :key="b">{{ b }}</li>
      </ul>

      <h2>Not owned buildings</h2>
      <ul>
        <li v-for="b in status.notOwnedBuildings" :key="b">{{ b }}</li>
      </ul>

      <h2>Private resources</h2>
      <ul>
        <li v-for="(val, key) in status.privateResources" :key="key">
          {{ key }}: {{ val }}
        </li>
      </ul>

      <h2>Global resources</h2>
      <ul>
        <li v-for="(val, key) in status.globalResources" :key="key">
          {{ key }}: {{ val }}
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  msg: string;
}>();

import { ref, onMounted, onUnmounted } from "vue";
import { getBackendIP, getUsername } from "@/utils";

const backendIP = getBackendIP();
let socket: WebSocket | null = null;
let username: string | null = getUsername();

const status = ref<{
  ownedBuildings: string[];
  notOwnedBuildings: string[];
  privateResources: Record<string, number>;
  globalResources: Record<string, number>;
} | null>(null);

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`);

  socket.onopen = () => {
    if (username != null) {
      socket!.send(JSON.stringify({ msgType: "join", data: username }));
    } else {
      console.log("error username not set is null in session storage");
    }
  };

  socket.onmessage = (event: MessageEvent) => {
    try {
      const msg = JSON.parse(event.data);

      if (msg.messageType === "statusInfo") {
        status.value = msg.data;
      }
    } catch (err) {
      console.error("Fel vid JSON-parse eller struktur:", err);
    }
  };

  socket.onclose = () => {};

  socket.onerror = () => {};
});

onUnmounted(() => {
  socket?.close();
});

const logout = () => {
  socket!.send(JSON.stringify({ msgType: "logout", data: username }));
  //socket!.close();
};

const buildSawmill = () => {
  if (socket) {
    socket.send(JSON.stringify({ msgType: "build", data: "sawmill" }));
  }
};
</script>

<style scoped></style>
