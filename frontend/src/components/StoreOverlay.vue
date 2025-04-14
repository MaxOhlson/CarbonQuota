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
          <v-col
            v-for="item in storeItems"
            :key="item.name"
            cols="12"
            sm="6"
            md="4"
          >
            <v-card class="pa-4" hover>
              <v-img :src="item.image" height="150" class="mb-3" />
              <v-card-title>{{ item.name }}</v-card-title>
            </v-card>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, defineProps, defineEmits } from "vue";

const props = defineProps<{ modelValue: boolean }>();
const emits = defineEmits(["update:modelValue"]);
const dialog = ref(props.modelValue);

watch(
  () => props.modelValue,
  (val) => (dialog.value = val)
);
watch(dialog, (val) => emits("update:modelValue", val));

const storeItems = [
  { name: "Sawmill", image: "https://via.placeholder.com/150?text=Sawmill" },
  { name: "waterpump", image: "https://via.placeholder.com/150?text=Elephant" },
  {
    name: "Steel Mill",
    image: "https://via.placeholder.com/150?text=Steel+Mill",
  },
];

function close() {
  dialog.value = false;
}
</script>
