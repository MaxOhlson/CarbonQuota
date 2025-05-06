<template>
  <v-dialog v-model="dialog" width="800" transition="dialog-bottom-transition" @click:outside="close">
    <v-card>
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>Global Market</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-card-text>
        <!-- Titlar för kolumner -->
        <v-row no-gutters class="font-weight-bold text-center mb-2">
          <v-col cols="2">User</v-col>
          <v-col cols="2">Resource</v-col>
          <v-col cols="2">Quantity</v-col>
          <v-col cols="2">Cost</v-col>
          <v-col cols="2">Least Honor Level</v-col>
        </v-row>

        <!-- Listan -->
        <v-list>
          <v-list-item v-for="(item, index) in items" :key="index" class="px-0">
            <v-row no-gutters class="w-100 text-center align-center">
              <v-col cols="2">{{ item.seller }}</v-col>
              <v-col cols="2">{{ item.resource }}</v-col>
              <v-col cols="2">{{ item.quantity }}</v-col>
              <v-col cols="2">{{ item.cost }}</v-col>
              <v-col cols="2">{{ item.honorLevel }}</v-col>
              <v-col cols="2">
                <v-btn color="green" @click="buyItem(item)" small>Buy</v-btn>
              </v-col>
            </v-row>
          </v-list-item>
        </v-list>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>


<script setup lang="ts">
import { ref, defineProps, defineEmits, watch } from "vue";
import type { MarketItemInfo } from "@/types"; // Om du har typen här

const props = defineProps<{
  modelValue: boolean;
  items: MarketItemInfo[];
}>();

const emits = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "buy-marketitem", item: MarketItemInfo): void;
}>();


const dialog = ref(props.modelValue);

watch(() => props.modelValue, (val) => (dialog.value = val));
watch(dialog, (val) => emits("update:modelValue", val));

function close() {
  dialog.value = false;
}

function buyItem(item: MarketItemInfo) {
  emits("buy-marketitem", item);
}
</script>
