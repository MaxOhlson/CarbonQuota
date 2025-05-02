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
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, defineProps, defineEmits, watch } from "vue";

const props = defineProps<{
  modelValue: boolean;
}>();

const emits = defineEmits(["update:modelValue"]);
const dialog = ref(props.modelValue);

watch(() => props.modelValue, (val) => (dialog.value = val));
watch(dialog, (val) => emits("update:modelValue", val));


function close() {
  dialog.value = false;
}
</script>
