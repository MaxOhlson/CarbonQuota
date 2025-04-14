<template>
  <v-main class="game-window">
    <div class="game-content">
      <img :src="bg" alt="Background" class="background-img" />
      <h1>Game Windoww!</h1>
    </div>
  </v-main>
</template>

<script setup lang="ts">
import bg from "@/assets/island.png";
</script>

<style scoped>
.game-window {
  background-size: auto;
  background-position: center;
  background-repeat: no-repeat;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}

.game-content h1 {
  font-size: 48px;
  color: #3fa14f;
}
</style>
