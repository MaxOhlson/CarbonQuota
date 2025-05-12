<template>
  <teleport to="body">
    <div v-if="dialog" class="overlay-background" @click.self="close">
      <div class="overlay-card">
        <h2>Leaderboard</h2>
        <ul>
          <li v-for="(user, index) in leaderboard" :key="user.username" class="leaderboard-item">
            <div class="user-info">
              <span :class="user.online ? 'dot dot-green' : 'dot dot-red'" class="dot"></span>
              <strong>{{ index + 1 }}. {{ user.username }}</strong> – Score: {{ user.score }}
            </div>
            <button class="visit-button" @click="visit(user.username)">Visit</button>
          </li>
        </ul>
      </div>
    </div>
  </teleport>
</template>


<script setup lang="ts">
import { ref, watch } from 'vue'
import type { LeaderboardUser } from '@/types.ts'

const props = defineProps<{
  modelValue: boolean
  leaderboard: LeaderboardUser[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'visitCity', usernameVisitCity: string): void
}>()

const dialog = ref(props.modelValue)

watch(() => props.modelValue, (v) => (dialog.value = v))
watch(dialog, (v) => emit('update:modelValue', v))

function close() {
  dialog.value = false
}

function visit(username: string) {
  console.log('trying to visiting city of', username)
  emit('visitCity', username)
}
</script>

<style scoped>
.overlay-background {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
}

.overlay-card {
  background-color: white;
  padding: 24px;
  border-radius: 12px;
  width: 90%;
  max-width: 400px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
}

.overlay-card h2 {
  margin-top: 0;
}

.overlay-card ul {
  list-style-type: none;
  padding: 0;
  margin: 16px 0;
}

.overlay-card li {
  margin-bottom: 10px;
}

.dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  margin-right: 6px;
  border-radius: 50%;
}

.dot-green {
  background-color: green;
}

.dot-red {
  background-color: red;
}


.leaderboard-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 6px;
}

.visit-button {
  background-color: #28a745;
  color: white;
  border: none;
  padding: 6px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

.visit-button:hover {
  background-color: #218838;
}
</style>
