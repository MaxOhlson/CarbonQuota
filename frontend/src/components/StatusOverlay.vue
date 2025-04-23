<template>
  <div class="status-overlay-fixed">
    <v-card class="pa-6" max-width="500" outlined variant="flat" color="#3FA14F"
      ><v-card-title class="text-h5 font-weight-bold"
        >Resources Overview</v-card-title
      >

      <v-card-text>
        <div v-if="Object.keys(status.privateResources).length">
          <h3>Private Resources</h3>
          <v-list density="compact">
            <v-list-item
              v-for="(value, key) in status.privateResources"
              :key="'private-' + key"
            >
              <v-list-item-title>
                {{ formatResourceName(key) }}: {{ value }}
              </v-list-item-title>
            </v-list-item>
          </v-list>
        </div>

        <div
          v-if="Object.keys(status.globalResources).length"
          class="status-card"
        >
          <h3>Global Resources</h3>
          <v-list density="compact">
            <v-list-item
              v-for="(value, key) in status.globalResources"
              :key="'global-' + key"
            >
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
  background-color: #3fa14f !important; /* Main background */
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

<script setup lang="ts">
defineProps<{
  status: {
    privateResources: Record<string, number>;
    globalResources: Record<string, number>;
  };
}>();

function formatResourceName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}
</script>
