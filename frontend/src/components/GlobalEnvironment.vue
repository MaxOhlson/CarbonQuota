<template>
  <div class="global-environment">
    <v-card class="pa-4" outlined variant="flat">
      <v-card-text>
        <h2 class="main-header">Global Environment</h2>
        <div class="resource-box">
          <v-list density="compact">
            <v-list-item v-for="(value, key) in globalResources" :key="'global-' + key">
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
const props = defineProps<{
  globalResources: Record<string, number>
}>();

function formatResourceName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}
</script>

<style scoped>
.global-environment {
  position: fixed;
  top: 20px;
  left: 280px; /* Assuming left menu is 280px wide */
  z-index: 999;
  max-width: 300px;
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

.v-list {
  background-color: transparent !important;
  padding: 0 16px;
}

.v-list-item-title {
  color: rgb(0, 0, 0);
  background-color: transparent !important;
  font-weight: 500;
}

h2.main-header {
  font-size: 20px;
  color: #000000;
  margin-bottom: 12px;
  font-weight: bold;
}

.resource-box {
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  background-color: #f9f9f9;
  padding: 8px;
}
</style> 