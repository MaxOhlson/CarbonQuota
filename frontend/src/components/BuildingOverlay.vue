<template>
  <v-dialog
    v-model="dialog"
    persistent
    max-width="480"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card elevation="4">
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>{{ building?.name }}</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close"><v-icon>mdi-close</v-icon></v-btn>
      </v-toolbar>

      <v-container>
        <v-img
          :src="building?.image"
          height="160"
          class="mb-4 rounded-lg elevation-2"
          v-if="building?.image"
        />

        <p class="text-body-2 mb-4">{{ building?.description }}</p>

        <v-alert type="info" dense v-if="building">
          Will contribute to climate with
          {{ building.footprint * workers }} co2.
        </v-alert>

        <v-divider class="my-4" v-if="building?.price?.length" />
        <h4 v-if="building?.price?.length" class="mb-2">Build Cost</h4>
        <v-chip-group v-if="building?.price?.length" column class="mb-4">
          <v-chip
            v-for="(r, i) in building?.price"
            :key="'price' + i"
            class="ma-1"
            label
          >
            {{ r.amount }} × {{ capitalize(r.type) }}
          </v-chip>
        </v-chip-group>

        <v-divider class="my-4" v-if="building?.tick?.length" />
        <div v-if="building?.tick?.length" class="my-4">
          <h4 class="mb-2">Tick Δ</h4>
          <div class="tags-container mb-4">
            <span
              v-for="(r, i) in building.tick"
              :key="`tick${i}`"
              class="tag"
              :class="r.amount * workers >= 0 ? 'green-chip' : 'red-chip'"
            >
              {{ signed(r.amount * workers) }} {{ capitalize(r.type) }}/tick
            </span>
          </div>
        </div>

        <h4 class="mb-2">Assign Citizens</h4>
        <v-slider
          v-model="workers"
          :max="building?.citizens || 100"
          step="1"
          thumb-label
          @input="updateSlider"
        />

        <v-btn color="primary" block @click="confirmCitizens">
          Set {{ workers }} Citizens
        </v-btn>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, defineProps, defineEmits } from "vue";

interface Resource {
  type: string;
  amount: number;
}

interface OverlayBuilding {
  name: string;
  image: string;
  description: string;
  price: Resource[];
  tick: Resource[];
  citizens: number;
  footprint: number;
}

const props = defineProps<{
  modelValue: boolean;
  building: OverlayBuilding | null;
  sliderValues: Record<string, number>;
}>();

const emits = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "update-slider", buildingName: string, value: number): void;
  (e: "set-citizens", buildingName: string, citizens: number): void;
}>();

const dialog = ref(props.modelValue);
const workers = ref(0);

const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const signed = (n: number) => (n > 0 ? "+" + n : n.toString());

// Combined watcher: sync dialog & seed workers on open or building change
watch(
  [() => props.modelValue, () => props.building],
  ([open, building]) => {
    // 1) mirror v-model
    dialog.value = open;

    // 2) seed workers ANY time we open with a valid building
    if (open && building) {
      const key = building.name.toLowerCase();
      workers.value = props.sliderValues[key] ?? building.citizens;
      console.log(
        `Seeding workers for "${building.name}" →`,
        workers.value,
        `(sliderValues['${key}']=`,
        props.sliderValues[key],
        "fallback=",
        building.citizens,
        ")"
      );
    }
  },
  { immediate: true }
);

// Mirror dialog changes back out
watch(dialog, (val) => emits("update:modelValue", val));

function updateSlider(value: number) {
  const v = Math.round(value);
  workers.value = v;
  if (props.building) {
    emits("update-slider", props.building.name.toLowerCase(), v);
  }
}

function confirmCitizens() {
  if (props.building) {
    emits("set-citizens", props.building.name.toLowerCase(), workers.value);
    close();
  }
}

function close() {
  dialog.value = false;
}
</script>

<style scoped>
p {
  line-height: 1.4;
}

.tag {
  display: inline-block;
  padding: 0.25rem 0.5rem; /* compact */
  font-size: 0.75rem; /* smaller */
  line-height: 1;
  border-radius: 9999px; /* full pill shape */
  margin: 0 0.25rem 0.25rem 0; /* right + bottom gap */
  font-weight: 500;
}

/* color variants */
.green-chip {
  background-color: #d1fae5;
  color: #047857;
}

.red-chip {
  background-color: #fee2e2;
  color: #991b1b;
}

/* optional wrapper to keep them in a row */
.tags-container {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
}
</style>
