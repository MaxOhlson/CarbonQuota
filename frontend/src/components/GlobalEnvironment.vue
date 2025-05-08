<template>
  <div class="global-environment">
    <v-card class="pa-4" outlined variant="flat">
      <v-card-text>
        <v-tooltip location="top" class="global-limit-tooltip">
          <template v-slot:activator="{ props }">
            <div class="main-header" v-bind="props">
              Global Environment: {{ getTotalGlobalResources() }}
            </div>
          </template>
          <div class="game-tooltip">
            <div class="tooltip-header">Global Environment</div>
            <div class="tooltip-content">
              The global environment represents the total sum of all shared world resources.
              These values reflect the current state of the environment across all players or cities.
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

.v-card {
  background-color: rgba(255, 255, 255, 0.95) !important;
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.v-card-text {
  background-color: transparent !important;
  color: #000000;
  padding: 0;
}

.main-header {
  font-size: 20px;
  font-weight: bold;
  color: #000000;
  padding: 4px 8px;
  cursor: help;
}

.global-limit-tooltip {
  z-index: 10000 !important;
}

.game-tooltip {
  background: rgba(63, 161, 79, 0.95);
  color: white;
  padding: 16px;
  border-radius: 10px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  border: 2px solid #aee571;
  max-width: 320px;
  backdrop-filter: blur(4px);
}

.tooltip-header {
  font-weight: bold;
  font-size: 1.1em;
  margin-bottom: 8px;
  color: #ffffff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.tooltip-content {
  font-size: 1em;
  line-height: 1.4;
  color: #ffffff;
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
