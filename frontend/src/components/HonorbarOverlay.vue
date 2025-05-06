<template>
  <div class="honor-bar-container-game">
    <div class="honor-bar-header">
      <span class="honor-bar-label-game">Honor Level</span>
    </div>
    <div class="honor-bar-game">
      <span v-for="n in 5" :key="n" :class="['honor-bar-segment-game', { filled: n <= honorLevel }]"
        :style="{ fontSize: '2.1rem', margin: '0 4px', transition: 'color 0.3s' }">
        {{ n <= honorLevel ? '★' : '☆' }} </span>
    </div>
    <div class="honor-bar-value-game">Level {{ honorLevel }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ honorLevel: number }>();
</script>

<style scoped>
.honor-bar-container-game {
  position: fixed;
  left: 50%;
  bottom: 0;
  transform: translateX(-50%);
  width: 340px;
  background: rgba(63, 161, 79, 0.92);
  border-radius: 18px 18px 0 0;
  box-shadow: 0 -4px 24px 0 rgba(63, 161, 79, 0.25), 0 2px 8px rgba(0, 0, 0, 0.12);
  padding: 10px 18px 8px 18px;
  z-index: 10;
  text-align: center;
  border: 2px solid #aee571;
  backdrop-filter: blur(2px);
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 220px;
}

.honor-bar-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 2px;
}

.honor-bar-label-game {
  color: #fff;
  font-weight: 700;
  font-size: 1.15rem;
  letter-spacing: 0.5px;
  text-shadow: 0 1px 4px #2e7d32cc;
}

.honor-bar-game {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 2px;
}

.honor-bar-segment-game {
  color: #B0B0B0;
  text-shadow: 0 2px 8px #fffde4, 0 1px 2px #2e7d32cc;
  transition: color 0.3s, text-shadow 0.3s;
}

.honor-bar-segment-game.filled {
  color: #FFD700;
  text-shadow: 0 0 12px #ffe082, 0 2px 8px #fffde4;
}

.honor-bar-value-game {
  color: #fff;
  font-size: 1.08rem;
  font-weight: 600;
  letter-spacing: 0.5px;
  text-shadow: 0 1px 4px #2e7d32cc;
  margin-top: 2px;
}

@media (max-width: 500px) {
  .honor-bar-container-game {
    width: 98vw;
    min-width: 0;
    padding: 8px 2vw 6px 2vw;
  }

  .honor-bar-label-game {
    font-size: 1rem;
  }

  .honor-bar-game span {
    font-size: 24px !important;
  }
}
</style>
