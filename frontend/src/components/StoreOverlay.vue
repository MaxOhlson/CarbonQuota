<template>
  <v-dialog
    v-model="dialog"
    persistent
    width="800"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card>
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>Store</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-container fluid>
        <v-row dense>
          <v-col v-for="item in storeItems" :key="item" cols="12" sm="6" md="4">
            <v-card class="pa-4" hover @click="buy(item)">
              <v-img :src="getImageUrl(item)" height="150" class="mb-3" />
              <v-card-title>{{ item }}</v-card-title>
            </v-card>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed, defineProps, defineEmits } from "vue";

const props = defineProps<{
  modelValue: boolean;
  status: {
    notOwnedBuildings: string[];
  } | null;
}>();

const emits = defineEmits(["update:modelValue", "buy-building"]);
const dialog = ref(props.modelValue);

watch(
  () => props.modelValue,
  (val) => (dialog.value = val)
);
watch(dialog, (val) => emits("update:modelValue", val));

// computed för att undvika null-problem
const storeItems = computed(() => props.status?.notOwnedBuildings || []);

function close() {
  dialog.value = false;
}

function getImageUrl(name: string): string {
  return new URL(
    `../assets/buildings/${name.toLowerCase()}.png`,
    import.meta.url
  ).href;
}

function buy(item: string) {
  emits("buy-building", item);
}
</script>
