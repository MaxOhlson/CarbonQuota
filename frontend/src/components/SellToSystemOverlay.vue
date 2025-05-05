<template>
  <v-dialog v-model="dialog" width="600" transition="dialog-bottom-transition" @click:outside="close">
    <v-card class="pa-6" color="#3FA14F" dark>
      <v-toolbar flat color="transparent">
        <v-toolbar-title>Sell Resources</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-card-text>
        <v-form>
          <v-row dense>
            <v-col cols="12" sm="6">
              <v-select v-model="selectedResource" :items="resourceOptions" label="Resource" outlined dense
                class="rounded-lg" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-text-field v-model="quantity" label="Quantity" type="number" outlined dense class="rounded-lg" />
            </v-col>

            <v-col cols="12" class="mb-4 text-white font-weight-bold">
              <v-btn color="#F44336" class="mb-4 text-white font-weight-bold" @click="sell" block>
                Sell
              </v-btn>
            </v-col>
          </v-row>
        </v-form>

      </v-card-text>


      <v-card class="pa-4 mb-6" color="white" elevation="2" rounded="lg">
        <v-card-title class="text-subtitle-1 font-weight-bold text-black">
          Prices for Resources
        </v-card-title>
        <v-divider class="mb-3" />

        <v-list density="compact">
          <v-list-item v-for="(value, name) in resourceValues" :key="name" class="py-1 px-2">
            <div class="d-flex justify-space-between w-100">
              <span class="text-capitalize text-grey-darken-2">{{ name }}</span>
              <span class="font-weight-bold text-black">{{ value }}</span>
            </div>
          </v-list-item>
        </v-list>
      </v-card>

    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { computed, ref, defineProps, defineEmits, watch } from "vue";

const props = defineProps<{
  modelValue: boolean;
  status: {
    privateResources: Record<string, number>;
  } | null;
  resourceValues: Record<string, number>;
}>();

const emits = defineEmits<{
  (e: "update:modelValue", value: boolean): void,
  (e: "sell-tosystem", resource: string, quantity: number): void
}>()

const dialog = ref(props.modelValue);
watch(() => props.modelValue, (val) => (dialog.value = val));
watch(dialog, (val) => emits("update:modelValue", val));

function close() {
  dialog.value = false;
}

// dummy form values (du sköter funktionalitet själv)
const selectedResource = ref("");
const quantity = ref(0);
const price = ref(0);

// här hämtar vi alla privata resurser och filtrerar bort "money", "pollution"
const resourceOptions = computed(() => {
  if (!props.status) return [];
  return Object.keys(props.status.privateResources)
    .filter((key) => !["money", "pollution", "carbonfootprint", "citizens"].includes(key.toLowerCase()))
    .map(formatName);
});

function formatName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}

const offers = computed(() => props.offers);


function sell() {
  console.log("Selling:", selectedResource.value, quantity.value, price.value);
  emits("sell-tosystem", selectedResource.value, Number(quantity.value), Number(price.value));
}
</script>

<style scoped>
.v-toolbar-title {
  letter-spacing: 1px;
}

.v-btn:hover {
  background-color: #d32f2f !important;
}

.v-select,
.v-text-field {
  background-color: rgba(255, 255, 255, 0.08);
}

.v-select:hover,
.v-text-field:hover {
  background-color: rgba(255, 255, 255, 0.12);
}
</style>
