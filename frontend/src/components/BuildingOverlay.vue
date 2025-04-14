<template>
  <v-dialog
    v-model="dialog"
    persistent
    width="400"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card>
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>{{ building?.name }}</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-container>
        <v-img :src="building?.image" height="150" class="mb-3" />

        <!-- Slider for workers -->
        <v-row>
          <v-col cols="12">
            <v-slider
              v-model="workers"
              :max="100"
              label="Workers"
              thumb-label
              @input="updateSlider"
            />
          </v-col>
        </v-row>

        <v-row>
          <v-col cols="12">
            <v-btn color="primary" block>Upgrade Building</v-btn>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, defineProps, defineEmits } from "vue";

// Define the props and emits
const props = defineProps<{
  modelValue: boolean;
  building: { name: string; image: string } | null;
  sliderValues: Record<string, number>;
}>();
const emits = defineEmits(["update:modelValue", "update-slider"]);

// Dialog state
const dialog = ref(props.modelValue);
const workers = ref(
  props.sliderValues[props.building?.name?.toLowerCase() || ""] || 50
); // Default slider value is 50

// Watch for prop changes
watch(
  () => props.modelValue,
  (val) => (dialog.value = val)
);
watch(dialog, (val) => emits("update:modelValue", val));

// Watch for building prop changes to update the workers value
watch(
  () => props.building,
  (newBuilding) => {
    if (newBuilding && props.sliderValues[newBuilding.name.toLowerCase()]) {
      workers.value = props.sliderValues[newBuilding.name.toLowerCase()];
    }
  }
);

// Update slider value for the selected building
function updateSlider(value: number) {
  if (props.building) {
    emits("update-slider", {
      buildingName: props.building.name.toLowerCase(),
      value,
    });
  }
}

function close() {
  dialog.value = false;
}
</script>
