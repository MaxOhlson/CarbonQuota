<template>
  <div class="status-overlay-fixed">
    <v-card class="pa-6" max-width="500" outlined variant="flat" color="#3FA14F">
      <v-card-text>
        <!-- PRIVATE SECTION -->
        <div class="section">
          <h2 class="main-header">Private</h2>

          <div v-if="Object.keys(cityResources).length" class="resource-box">
            <h3>City Resources</h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in cityResources" :key="'city-' + key">
                <v-list-item-title>
                  <v-tooltip location="top" class="global-limit-tooltip">
                    <template v-slot:activator="{ props }">
                      <span v-bind="props" class="resource-name-with-tooltip">
                        {{ formatResourceName(key) }}: {{ value }}
                        <v-icon size="small" class="info-icon">mdi-information-outline</v-icon>
                      </span>
                    </template>
                    <div class="game-tooltip">
                      <div class="tooltip-header">{{ formatResourceName(key) }}</div>
                      <div class="tooltip-content">{{ getResourceExplanation(key) }}</div>
                    </div>
                  </v-tooltip>
                </v-list-item-title>
              </v-list-item>
            </v-list>
          </div>

          <div v-if="Object.keys(limitedResources).length" class="resource-box">
            <h3>Limited Resources</h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in limitedResources" :key="'limited-' + key">
                <v-list-item-title class="limited-resource-row">
                  <div class="resource-info">
                    <v-tooltip location="top" class="global-limit-tooltip">
                      <template v-slot:activator="{ props }">
                        <span v-bind="props" class="resource-name-with-tooltip">
                          {{ formatResourceName(key) }}: {{ value }}
                          <v-icon size="small" class="info-icon">mdi-information-outline</v-icon>
                        </span>
                      </template>
                      <div class="game-tooltip">
                        <div class="tooltip-header">{{ formatResourceName(key) }}</div>
                        <div class="tooltip-content">{{ getResourceExplanation(key) }}</div>
                      </div>
                    </v-tooltip>

                    <v-tooltip location="top" class="global-limit-tooltip"
                      v-if="status.globalLimitedResources[key] !== undefined">
                      <template v-slot:activator="{ props }">
                        <span v-bind="props" class="global-limit">
                          / {{ status.globalLimitedResources[key] }}
                          <v-icon size="small" class="info-icon">mdi-information-outline</v-icon>
                        </span>
                      </template>
                      <div class="game-tooltip">
                        <div class="tooltip-header">Global Resource Limit</div>
                        <div class="tooltip-content">
                          This is the total amount of {{ formatResourceName(key) }} available in the world.
                          Once this limit is reached, no more can be harvested.
                        </div>
                      </div>
                    </v-tooltip>
                  </div>
                </v-list-item-title>
              </v-list-item>
            </v-list>
          </div>

          <div v-if="Object.keys(climateResources).length" class="resource-box">
            <h3>Climate Resources</h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in climateResources" :key="'climate-' + key">
                <v-list-item-title>
                  <v-tooltip location="top" class="global-limit-tooltip">
                    <template v-slot:activator="{ props }">
                      <span v-bind="props" class="resource-name-with-tooltip">
                        {{ formatResourceName(key) }}: {{ value }}
                        <v-icon size="small" class="info-icon">mdi-information-outline</v-icon>
                      </span>
                    </template>
                    <div class="game-tooltip">
                      <div class="tooltip-header">{{ formatResourceName(key) }}</div>
                      <div class="tooltip-content">{{ getResourceExplanation(key) }}</div>
                    </div>
                  </v-tooltip>
                </v-list-item-title>
              </v-list-item>
            </v-list>
          </div>
        </div>
      </v-card-text>
    </v-card>
  </div>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
  status: {
    globalResources: Record<string, number>,
    globalLimitedResources: Record<string, number>
  },
  cityResources?: Record<string, number>,
  limitedResources?: Record<string, number>,
  climateResources?: Record<string, number>
}>(), {
  cityResources: () => ({}),
  limitedResources: () => ({}),
  climateResources: () => ({})
});

function formatResourceName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}


function getResourceExplanation(name: string): string {
  const explanations: Record<string, string> = {
    citizens: 'Citizens represent the population of your city and are required for operating buildings and generating productivity.',
    electricity: 'Electricity powers your city’s infrastructure and is needed for advanced buildings and technologies.',
    money: 'Money is used for trading, building construction, and other essential city operations.',

    coal: 'Coal is a limited fossil fuel resource used for energy production and industrial processes.',
    steel: 'Steel is a refined resource used in construction, machinery, and advanced buildings.',
    tree: 'Trees are harvested for wood, used in various construction and crafting tasks.',
    water: 'Water is required for agriculture, population health, and basic survival.',

    carbonfootprint: 'Carbon footprint measures the environmental impact of your city’s industrial and energy activities.',
    pollution: 'Pollution accumulates from various city actions and can negatively impact citizen health and the environment.'
  };

  return explanations[name.toLowerCase()] || 'This resource is used for various purposes in the game.';
}

</script>

<style scoped>
.status-overlay-fixed {
  position: fixed;
  top: 0;
  right: 0;
  z-index: 9999;
  pointer-events: auto;
  color: #ffffff;
  background-color: #ffffff;
  border-radius: 0 0 0 95px;
}

.v-card {
  background-color: #ffffff !important;
  border-radius: 12px;
  max-width: 500px;
}

.v-card-text {
  background-color: transparent !important;
  color: #000000;
  padding: 0;
}

.v-list {
  background-color: transparent !important;
  padding-left: 28px;
  padding-right: 28px;
}

.v-list-item-title {
  color: rgb(0, 0, 0);
  background-color: transparent !important;
  font-weight: bold;
}

h2.main-header {
  font-size: 24px;
  color: #000000;
  margin-bottom: 12px;
  padding-left: 16px;
  font-weight: bold;
}

h3 {
  margin-top: 12px;
  font-size: 20px;
  color: rgb(0, 0, 0);
  padding-left: 16px;
  font-weight: bold;
  background-color: transparent !important;
}

.section {
  margin-bottom: 32px;
}

.resource-box {
  border: 1px solid #ccc;
  border-radius: 8px;
  margin: 8px 16px;
  padding: 8px;
  background-color: #f9f9f9;
}

.limited-resource-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.resource-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.resource-name {
  font-weight: 500;
}

.resource-value {
  font-weight: 600;
}

.global-limit {
  color: #666;
  font-weight: normal;
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 0.9em;
}

.info-icon {
  color: #666;
  font-size: 16px;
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
  font-size: 1.2em;
  margin-bottom: 10px;
  color: #ffffff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.tooltip-content {
  font-size: 1.05em;
  line-height: 1.5;
  color: #ffffff;
}

.resource-name-with-tooltip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: help;
}

:deep(.v-overlay__content) {
  z-index: 10000 !important;
  background: transparent !important;
}

:deep(.v-overlay__scrim) {
  background: transparent !important;
  opacity: 0 !important;
}

:deep(.v-overlay) {
  background: transparent !important;
}
</style>
