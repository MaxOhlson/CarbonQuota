<template>
  <div class="status-overlay-fixed">
    <v-card class="pa-6" max-width="500" outlined variant="flat" color="#3FA14F">
      <v-card-text>
        <div v-if="Object.keys(cityResources).length">
          <h3>City Resources</h3>
          <v-list density="compact">
            <v-list-item v-for="(value, key) in cityResources" :key="'city-' + key">
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>

        <div v-if="Object.keys(limitedResources).length">
          <h3>Limited Resources</h3>
          <v-list density="compact">
            <v-list-item v-for="(value, key) in limitedResources" :key="'limited-' + key">
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>

        <div v-if="Object.keys(climateResources).length">
          <h3>Climate Resources</h3>
          <v-list density="compact">
            <v-list-item v-for="(value, key) in climateResources" :key="'climate-' + key">
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>

        <div v-if="Object.keys(status.globalResources).length" class="status-card">
          <h3>Global Environment</h3>
          <v-list density="compact">
            <v-list-item v-for="(value, key) in status.globalResources" :key="'global-' + key">
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>

        <div v-if="Object.keys(status.globalLimitedResources).length" class="status-card">
          <h3>Global Limited Resources</h3>
          <v-list density="compact">
            <v-list-item v-for="(value, key) in status.globalLimitedResources" :key="'global-limited-' + key">
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>
      </v-card-text>
    </v-card>
  </div>
</template>


<script setup lang="ts">
import { onMounted, reactive } from "vue";


const props = withDefaults(defineProps<{
  status: { globalResources: Record<string, number>, globalLimitedResources: Record<string, number> },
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
</script>
<style scoped>
.status-overlay-fixed {
  position: fixed;
  top: 0px;
  right: 0px;
  z-index: 9999;
  pointer-events: auto;
  color: #3fa14f;
  background-color: #3fa14f;
  border-radius: 0 0 0 95px;
}

.v-card {
  background-color: #3fa14f !important;
  /* Main background */
  border-radius: 12px;
}

.v-card-title {
  color: white;
}

.v-card-text {
  background-color: transparent !important;
  color: aqua;
  padding: 0;
}

.v-list {
  background-color: transparent !important;
  padding-left: 28px;
}

.v-list-item-title {
  color: white;
  background-color: transparent !important;
}

h3 {
  margin-top: 12px;
  font-size: 16px;
  color: white;
  padding-left: 16px;
  background-color: transparent !important;
}
</style>
