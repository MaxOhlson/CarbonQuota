<template>
  <v-dialog
    v-model="dialog"
    width="600"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card class="pa-6 dialog-card" dark>
      <v-toolbar flat color="transparent">
        <v-toolbar-title class="text-h6 font-weight-bold"
          >Sell Resources</v-toolbar-title
        >
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-card-text>
        <!-- SELL FORM -->
        <v-form>
          <v-row dense class="mb-2">
            <v-col cols="12" sm="4">
              <v-select
                v-model="selectedResource"
                :items="resourceOptions"
                label="Resource"
                outlined
                dense
                hide-details
              />
            </v-col>

            <v-col cols="12" sm="4">
              <v-text-field
                v-model="quantity"
                label="Quantity"
                type="number"
                outlined
                dense
                hide-details
              />
            </v-col>

            <v-col cols="12" sm="4">
              <v-text-field
                v-model="price"
                label="Price"
                type="number"
                outlined
                dense
                hide-details
              />
            </v-col>

            <v-col cols="12" sm="6">
              <v-select
                v-model="selectedHonorLevel"
                :items="honorLevels"
                label="Least Honor Level"
                outlined
                dense
                hide-details
              />
            </v-col>

            <v-col cols="12" sm="6" class="d-flex align-end">
              <v-btn
                color="deep-orange accent-4"
                @click="sell"
                block
                class="text-white font-weight-bold"
              >
                Sell
              </v-btn>
            </v-col>
          </v-row>
        </v-form>

        <v-divider class="my-4" />
        <h3 class="mb-4 text-white font-weight-bold">Active offers</h3>

        <v-row
          no-gutters
          class="w-100 px-4 pb-2 text-white font-weight-medium subtitle-2"
        >
          <v-col cols="3">Resource</v-col>
          <v-col cols="2" class="text-center">Quantity</v-col>
          <v-col cols="2" class="text-right">Price</v-col>
          <v-col cols="3" class="text-right">Honor Level</v-col>
          <v-col cols="2"></v-col>
        </v-row>

        <v-list dense class="offer-list">
          <v-list-item
            v-for="(offer, index) in offers"
            :key="index"
            class="py-2"
          >
            <v-row no-gutters class="w-100 px-4 align-center">
              <v-col cols="3">
                <strong>{{ offer.resource }}</strong>
              </v-col>
              <v-col cols="2" class="text-center">{{ offer.quantity }}</v-col>
              <v-col cols="2" class="text-right">{{ offer.cost }}</v-col>
              <v-col cols="2" class="text-right">{{ offer.honorLevel }}</v-col>
              <v-col cols="3" class="text-right">
                <v-btn color="red lighten-1" @click="remove(offer)" small
                  >Remove</v-btn
                >
              </v-col>
            </v-row>
          </v-list-item>
        </v-list>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>
<script setup lang="ts">
import { computed, ref, defineProps, defineEmits, watch } from "vue";
import type { MarketItemInfo } from "@/types";

const props = defineProps<{
  modelValue: boolean;
  status: {
    privateResources: Record<string, number>;
  } | null;
  offers: MarketItemInfo[];
}>();

const emits = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (
    e: "sell-marketitem",
    resource: string,
    quantity: number,
    price: number,
    honor: number
  ): void;
  (e: "remove-marketitem", offer: MarketItemInfo): void;
}>();

const dialog = ref(props.modelValue);
watch(
  () => props.modelValue,
  (val) => (dialog.value = val)
);
watch(dialog, (val) => emits("update:modelValue", val));

function close() {
  dialog.value = false;
}

const selectedHonorLevel = ref<number>(1);
console.log("Selected honor level:", selectedHonorLevel.value);
const selectedResource = ref("");
const quantity = ref(0);
const price = ref(0);

// här hämtar vi alla privata resurser och filtrerar bort "money", "pollution"
const resourceOptions = computed(() => {
  if (!props.status) return [];
  return Object.keys(props.status.privateResources)
    .filter(
      (key) =>
        !["money", "pollution", "carbonfootprint"].includes(key.toLowerCase())
    )
    .map(formatName);
});

const honorLevels = [1, 2, 3, 4, 5];

function formatName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
}

const offers = computed(() => props.offers);

function sell() {
  console.log("Selling:", selectedResource.value, quantity.value, price.value);
  emits(
    "sell-marketitem",
    selectedResource.value,
    Number(quantity.value),
    Number(price.value),
    Number(selectedHonorLevel.value)
  );
}

function remove(offer: MarketItemInfo) {
  emits("remove-marketitem", offer);
}
</script>

<style scoped>
.dialog-card {
  background-color: #3fa14f;
  border-radius: 12px;
  color: white;
}

.v-label,
.v-input__control,
.v-input__slot,
.v-select__selection,
.v-list-item,
.v-list-item-title {
  color: black !important;
}

h3,
.v-toolbar-title {
  color: white;
}

.offer-list {
  border-radius: 8px;
  padding: 8px 0;
}

.remove-btn {
  margin-left: 8px;
}
</style>
