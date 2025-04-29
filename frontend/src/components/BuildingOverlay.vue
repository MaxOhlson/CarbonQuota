<template>
  <v-dialog v-model="dialog" persistent width="400" transition="dialog-bottom-transition" @click:outside="close">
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

        <!-- Production info -->
        <v-row v-if="building?.materials?.length">
          <v-col cols="12">
            <strong>Produces:</strong>
            <div v-for="mat in building.materials" :key="mat.name">
              {{ mat.name }} ({{
                (mat.ratePerWorker * workers).toFixed(1)
              }}/tick)
            </div>
          </v-col>
        </v-row>

        <!-- Slider for workers -->
        <v-row>
          <v-col cols="12">
            <v-slider v-model="workers" :max="100" step="1" label="Workers" thumb-label @input="updateSlider" />
          </v-col>
        </v-row>

        <!-- Set Citizens Button -->
        <v-row>
          <v-col cols="12">
            <v-btn color="primary" block @click="confirmCitizens">
              Set Citizens
            </v-btn>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed, defineProps, defineEmits } from "vue";

// Define the props and emits
const props = defineProps<{
  modelValue: boolean;
  building: {
    name: string;
    image: string;
    materials: {
      name: string;
      ratePerWorker: number;
    }[];
  } | null;
  sliderValues: Record<string, number>;
}>();

const emits = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'update-slider', buildingName: string, value: number): void
  (e: 'set-citizens', buildingName: string, citizens: number): void
}>()

// Dialog state
const dialog = ref(props.modelValue);
const workers = ref(
  props.sliderValues[props.building?.name?.toLowerCase() || ""] || 50
);

// Sync dialog state with external modelValue
watch(
  () => props.modelValue,
  (val) => (dialog.value = val)
);
watch(dialog, (val) => emits("update:modelValue", val));

// Update workers value when building changes
watch(
  () => props.building,
  (newBuilding) => {
    if (newBuilding) {
      const saved = props.sliderValues[newBuilding.name.toLowerCase()] ?? 50;
      workers.value = saved;
    }
  }
);

// Emit slider updates
function updateSlider(value: number) {
  value = Math.round(value); // Just in case!
  workers.value = value;
  if (props.building) {
    emits("update-slider", {
      buildingName: props.building.name.toLowerCase(),
      value,
    });
  }
}

// When "Set Citizens" is clicked
function confirmCitizens() {
  if (props.building) {
    console.log("i buildoverlay ", props.building.name.toLowerCase())
    console.log("i buildoverlay", workers.value)
    emits('set-citizens', props.building.name.toLowerCase(), workers.value)
    close();
  }
}

// Close dialog
function close() {
  dialog.value = false;
}
</script>
