<template>
  <div class="status-overlay-fixed">
    <v-card class="pa-4 status-card" max-width="400" outlined variant="flat">
      <v-card-text>
        <!-- PRIVATE SECTION -->
        <div class="section">
          <h2 class="main-header">
            {{ cityName }}
          </h2>

          <div v-if="Object.keys(cityResources).length" class="resource-box">
            <h3>
              Stats
            </h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in cityResources" :key="'city-' + key" class="resource-item">
                <v-list-item-title>
                  <v-tooltip location="top" class="global-limit-tooltip">
                    <template v-slot:activator="{ props }">
                      <span v-bind="props" class="resource-name-with-tooltip">
                        <span class="resource-icon">
                          <img v-if="typeof getResourceIcon(key) === 'string' && getResourceIcon(key).endsWith('.png')" :src="getResourceIcon(key)" :alt="formatResourceName(key)">
                          <span v-else>{{ getResourceIcon(key) }}</span>
                        </span>
                        {{ formatResourceName(key) }}: {{ value }}{{ key.toLowerCase() === 'citizens' ? ` (Working: ${status.totalWorkingCitizens})` : '' }}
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
            <h3>
              Limited
            </h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in limitedResources" :key="'limited-' + key" class="resource-item">
                <v-list-item-title class="limited-resource-row">
                  <div class="resource-info">
                    <v-tooltip location="top" class="global-limit-tooltip">
                      <template v-slot:activator="{ props }">
                        <span v-bind="props" class="resource-name-with-tooltip">
                          <span class="resource-icon">
                            <img v-if="typeof getResourceIcon(key) === 'string' && getResourceIcon(key).endsWith('.png')" :src="getResourceIcon(key)" :alt="formatResourceName(key)">
                            <span v-else>{{ getResourceIcon(key) }}</span>
                          </span>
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
                        <span v-bind="props" class="resource-name-with-tooltip">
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
            <h3>
              Climate
            </h3>
            <v-list density="compact">
              <v-list-item v-for="(value, key) in climateResources" :key="'climate-' + key" class="resource-item">
                <v-list-item-title>
                  <v-tooltip location="top" class="global-limit-tooltip">
                    <template v-slot:activator="{ props }">
                      <span v-bind="props" class="resource-name-with-tooltip">
                        <span class="resource-icon">
                          <img v-if="typeof getResourceIcon(key) === 'string' && getResourceIcon(key).endsWith('.png')" :src="getResourceIcon(key)" :alt="formatResourceName(key)">
                          <span v-else>{{ getResourceIcon(key) }}</span>
                        </span>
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
import { getUsername } from "@/utils";
import citizensImg from '@/assets/resources/citizens.png';
import coalImg from '@/assets/resources/coal.png';
import steelImg from '@/assets/resources/steel.png';
import treeImg from '@/assets/resources/tree.png';
import waterImg from '@/assets/resources/water.png';
import carbonfootprintImg from '@/assets/resources/carbonfootprint.png';
import pollutionImg from '@/assets/resources/pollution.png';
import electricityImg from '@/assets/resources/electricity.png';
import moneyImg from '@/assets/resources/money.png';

const username = getUsername();
const cityName = username ? `${username}'s City` : 'Private';

const props = withDefaults(defineProps<{
  status: {
    globalResources: Record<string, number>,
    globalLimitedResources: Record<string, number>,
    totalWorkingCitizens: number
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
  if (name.toLowerCase() === 'carbonfootprint') {
    return 'Carbon Footprint';
  }
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}

function getResourceExplanation(name: string): string {
  const explanations: Record<string, string> = {
    citizens: 'Can be put to work in buildings. Increase with good honor, decrease with bad honor.',
    electricity: 'Generated every tick, used by some buildings and generated by some.',
    money: 'Increased every tick, used to buy buildings.',
    coal: 'Generated in a mine.',
    steel: 'Generated in a mine.',
    tree: 'Generated in a sawmill.',
    water: 'Generated by water pumps.',
    carbonfootprint: 'Total amount of pollution. Naturally decreases over time, can be lowered with a forest dome or recycling plant.',
    pollution: 'Current pollution generated by active buildings, current addition to carbon footprint.'
  };

  return explanations[name.toLowerCase()] || 'This resource is used for various purposes in the game.';
}

function getResourceIcon(key: string): string {
  const icons: Record<string, string> = {
    citizens: citizensImg,
    electricity: electricityImg,
    money: moneyImg,
    coal: coalImg,
    steel: steelImg,
    tree: treeImg,
    water: waterImg,
    carbonfootprint: carbonfootprintImg,
    pollution: pollutionImg,
  };
  return icons[key.toLowerCase()] || '❓';
}
</script>

<style scoped>
.status-overlay-fixed {
  position: fixed;
  top: 0;
  right: 0;
  z-index: 100;
  pointer-events: auto;
  color: #ffffff;
  background-color: transparent;
  border-radius: 0 0 0 95px;
}

.status-card {
  background: linear-gradient(135deg, rgba(76, 175, 80, 0.85) 0%, rgba(56, 142, 60, 0.85) 100%) !important;
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border: 2px solid rgba(165, 214, 167, 0.5);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.status-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 12px rgba(0, 0, 0, 0.15);
}

.v-card-text {
  background-color: transparent !important;
  color: #ffffff;
  padding: 0;
}

.v-list {
  background-color: transparent !important;
  padding-left: 12px;
  padding-right: 12px;
}

.v-list-item {
  min-height: 32px !important;
  padding: 0 8px !important;
  transition: background-color 0.2s ease;
}

.v-list-item:hover {
  background-color: rgba(255, 255, 255, 0.08) !important;
  border-radius: 4px;
}

.v-list-item-title {
  color: #ffffff;
  background-color: transparent !important;
  font-weight: bold;
  font-size: 0.95em;
}

h2.main-header {
  font-size: 24px;
  color: #ffffff;
  margin-bottom: 6px;
  padding-left: 12px;
  font-weight: bold;
  display: flex;
  align-items: center;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

h3 {
  margin-top: 6px;
  font-size: 20px;
  color: #ffffff;
  padding-left: 12px;
  font-weight: bold;
  background-color: transparent !important;
  display: flex;
  align-items: center;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.section {
  margin-bottom: 12px;
}

.resource-box {
  border: 1px solid rgba(165, 214, 167, 0.3);
  border-radius: 8px;
  margin: 2px 12px;
  padding: 4px;
  background-color: rgba(255, 255, 255, 0.06);
  transition: background-color 0.2s ease;
}

.resource-box:hover {
  background-color: rgba(255, 255, 255, 0.1);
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

.resource-name-with-tooltip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: help;
  transition: transform 0.2s ease;
  color: #ffffff;
  font-weight: bold;
  font-size: 0.95em;
}

.resource-name-with-tooltip:hover {
  transform: translateX(2px);
}

.resource-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: rgba(165, 214, 167, 0.15);
  transition: background-color 0.2s ease;
  font-size: 20px;
  line-height: 1;
  margin-right: 8px;
  overflow: hidden;
}

.resource-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.resource-name-with-tooltip:hover .resource-icon {
  background: rgba(165, 214, 167, 0.25);
}

.info-icon {
  color: rgba(255, 255, 255, 0.6);
  font-size: 16px;
  transition: color 0.2s ease;
}

.resource-name-with-tooltip:hover .info-icon {
  color: #ffffff;
}

.global-limit-tooltip {
  z-index: 10000 !important;
}

.game-tooltip {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.95) 0%, rgba(230, 245, 230, 0.95) 100%);
  color: #2e7d32;
  padding: 16px;
  border-radius: 10px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  border: 2px solid rgba(76, 175, 80, 0.3);
  max-width: 320px;
  backdrop-filter: blur(4px);
}

.tooltip-header {
  font-weight: bold;
  font-size: 1.2em;
  margin-bottom: 10px;
  color: #2e7d32;
  text-shadow: none;
}

.tooltip-content {
  font-size: 1.05em;
  line-height: 1.5;
  color: #1b5e20;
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
