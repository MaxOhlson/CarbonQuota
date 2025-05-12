<script setup lang="ts">
import { defineProps, defineEmits } from 'vue'
import GameWindow from '@/components/GameWindow.vue'
import type { WorldStatus } from '@/types'

const props = defineProps<{
  visitedStatus: WorldStatus | null
}>()

const emit = defineEmits<{
  (e: 'back'): void
}>()

function goBack() {
  emit('back')
}
</script>

<template>
  <!-- TODO:-->
  <!-- Big problem with island taking very long to load if at all, something to do with the flexibility (buildings relative -->
  <!-- to the size of the island). when i did absoulute positioning the island loaded instantly, but then the scaling didnt work anymore. -->
  <div class="other-city-overlay">
    <template v-if="visitedStatus">
      <GameWindow :status="visitedStatus"
        :owned-buildings="(visitedStatus.ownedBuildings || []).map(b => b.name.toLowerCase())"
        @building-clicked="() => { }" />

      <div class="buildings-list">
        <h2>Buildings in this city</h2>
        <ul>
          <li v-for="b in visitedStatus.ownedBuildings" :key="b.name">
            {{ b.name }} – {{ b.citizens }} citizens
          </li>
        </ul>
      </div>
    </template>

    <div v-else class="loading-box">
      <p>Loading city...</p>
    </div>

    <button class="icon-button" @click="goBack" title="Back">
      <svg xmlns="http://www.w3.org/2000/svg" class="icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
      </svg>
    </button>
  </div>
</template>

<style scoped>
.other-city-overlay {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background-color: #f8f8f8;
}

.icon-button {
  position: absolute;
  top: 20px;
  left: 20px;
  background: #3fa14f;
  border: none;
  border-radius: 50%;
  width: 44px;
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  cursor: pointer;
  z-index: 10;
}

.icon-button:hover {
  background: #368e44;
}

.icon {
  width: 24px;
  height: 24px;
}

.buildings-list {
  position: absolute;
  bottom: 20px;
  left: 20px;
  background-color: white;
  padding: 12px 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  max-height: 200px;
  overflow-y: auto;
  z-index: 10;
}

.loading-box {
  position: absolute;
  top: 40%;
  left: 50%;
  transform: translate(-50%, -50%);
  background-color: #3fa14f;
  color: white;
  font-size: 1.4rem;
  font-weight: bold;
  padding: 20px 32px;
  border-radius: 12px;
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.2);
  z-index: 5;
  text-align: center;
}
</style>
