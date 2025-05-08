<template>
  <div class="global-environment">
    <v-card class="pa-3 environment-card" outlined variant="flat">
      <v-card-text>
        <v-tooltip location="top" class="global-limit-tooltip">
          <template v-slot:activator="{ props }">
            <div class="main-header" v-bind="props">
              <div class="icon-container">
                <v-icon size="small" class="mr-2 earth-icon">mdi-earth</v-icon>
                <div class="pulse-ring"></div>
              </div>
              <div class="text-container">
                <span class="label">Global Environment</span>
                <span class="value">{{ getTotalGlobalResources() }}</span>
              </div>
            </div>
          </template>
          <div class="game-tooltip">
            <div class="tooltip-header">
              <v-icon size="small" class="mr-2">mdi-earth</v-icon>
              Global Environment
            </div>
            <div class="tooltip-content">
              The global environment represents the total pollution made by all players in the world. 
              <div class="warning-text">
                <v-icon size="small" class="mr-1">mdi-alert</v-icon>
                Beware: a higher number increases the risk for disaster!
              </div>
            </div>
          </div>
        </v-tooltip>
      </v-card-text>
    </v-card>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  globalResources: Record<string, number>
}>();

function getTotalGlobalResources(): number {
  return Object.values(props.globalResources).reduce((sum, value) => sum + value, 0);
}
</script>

<style scoped>
.global-environment {
  position: fixed;
  top: 20px;
  left: 280px;
  z-index: 999;
  max-width: 400px;
}

.environment-card {
  background: linear-gradient(135deg, rgba(76, 175, 80, 0.85) 0%, rgba(56, 142, 60, 0.85) 100%) !important;
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border: 2px solid rgba(165, 214, 167, 0.5);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.environment-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 12px rgba(0, 0, 0, 0.15);
}

.v-card-text {
  background-color: transparent !important;
  color: #ffffff;
  padding: 0;
}

.main-header {
  font-size: 18px;
  font-weight: bold;
  color: #ffffff;
  padding: 4px 8px;
  cursor: help;
  display: flex;
  align-items: center;
  gap: 12px;
}

.icon-container {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.earth-icon {
  color: #ffffff;
  filter: drop-shadow(0 2px 2px rgba(0, 0, 0, 0.2));
  animation: float 3s ease-in-out infinite;
}

.pulse-ring {
  position: absolute;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: rgba(165, 214, 167, 0.15);
  animation: pulse 2s ease-out infinite;
}

.text-container {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.label {
  font-size: 14px;
  opacity: 0.9;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.value {
  font-size: 20px;
  font-weight: bold;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
}

.global-limit-tooltip {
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

.warning-text {
  margin-top: 8px;
  padding: 8px;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 6px;
  display: flex;
  align-items: center;
  color: #ffeb3b;
  font-weight: bold;
}

@keyframes float {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-3px);
  }
}

@keyframes pulse {
  0% {
    transform: scale(0.8);
    opacity: 1;
  }
  100% {
    transform: scale(1.5);
    opacity: 0;
  }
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
