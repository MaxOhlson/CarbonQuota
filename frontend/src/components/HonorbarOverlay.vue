<template>
  <div class="honor-bar-container-game">
    <v-tooltip location="top" class="honor-tooltip">
      <template v-slot:activator="{ props }">
        <div class="honor-bar-header" v-bind="props">
          <span class="honor-bar-label-game">Honor Level</span>
        </div>
      </template>
      <div class="game-tooltip">
        <div class="tooltip-header">
          <v-icon size="small" class="mr-2">mdi-shield-star</v-icon>
          Honor System
        </div>
        <div class="tooltip-content">
          Your honor level is affected by your carbon footprint and environmental impact. 
          <div class="benefit-text">
            <v-icon size="small" class="mr-1">mdi-handshake</v-icon>
            Higher honor can lead to better trading opportunities with other players!
          </div>
        </div>
      </div>
    </v-tooltip>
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

.honor-tooltip {
  z-index: 10000 !important;
}

.game-tooltip {
  background: linear-gradient(135deg, rgba(76, 175, 80, 0.95) 0%, rgba(56, 142, 60, 0.95) 100%);
  color: white;
  padding: 16px;
  border-radius: 10px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  border: 2px solid rgba(165, 214, 167, 0.5);
  max-width: 320px;
  backdrop-filter: blur(4px);
}

.tooltip-header {
  font-weight: bold;
  font-size: 1.1em;
  margin-bottom: 8px;
  color: #ffffff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  display: flex;
  align-items: center;
}

.tooltip-content {
  font-size: 1em;
  line-height: 1.4;
  color: #ffffff;
}

.benefit-text {
  margin-top: 8px;
  padding: 8px;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 6px;
  display: flex;
  align-items: center;
  color: #aee571;
  font-weight: bold;
}

:deep(.v-overlay__content) {
  background: transparent !important;
  box-shadow: none !important;
}

:deep(.v-overlay__scrim) {
  background: transparent !important;
  opacity: 0 !important;
}
</style>
