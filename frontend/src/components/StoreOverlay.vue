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
              <v-card-title class="text-h6 font-weight-medium text-center">
                {{ item }}
              </v-card-title>
              <v-card-subtitle
                class="text-center font-weight-bold"
                :class="canAfford(item) ? 'text-success' : 'text-error'"
              >
              ¢{{ getPrice(item) }} 
              </v-card-subtitle>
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
  prices: Record<string, number>;
  resources: Record<string, number>;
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

function getPrice(item: string): number {
  return props.prices[item.toLowerCase()] ?? 0;
}

const canAfford = (item: string): boolean => {
  const price = getPrice(item);
  return getMoney() >= price;
};

function getMoney(): number {
  return props.resources.Money ?? 0;
}

function buy(item: string) {
  emits("buy-building", item);
}
</script>
