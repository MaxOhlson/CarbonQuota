<template>
  <v-dialog
    v-model="dialog"
    persistent
    max-width="480"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card elevation="4">
      <!-- ───────────────── Toolbar ───────────────── -->
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>{{ building?.name }}</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close"><v-icon>mdi-close</v-icon></v-btn>
      </v-toolbar>

      <!-- ───────────────── Image & Description ───── -->
      <v-container>
        <v-img
          :src="building?.image"
          height="160"
          class="mb-4 rounded-lg elevation-2"
          v-if="building?.image"
        />

        <p class="text-body-2 mb-4">{{ building?.description }}</p>

        <!-- Citizens requirement -->
        <v-alert type="info" dense v-if="building">
          Needs {{ building.citizens }} citizens to run at 100 %.
        </v-alert>

        <!-- ───────────────── Price (one‑time cost) ── -->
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

        <!-- ───────────────── Per‑tick change ───────── -->
        <v-divider class="my-4" v-if="building?.tick?.length" />
        <h4 v-if="building?.tick?.length" class="mb-2">Tick Δ</h4>
        <v-chip-group v-if="building?.tick?.length" column class="mb-4">
          <v-chip
            v-for="(r, i) in building?.tick"
            :key="'tick' + i"
            :color="r.amount >= 0 ? 'green' : 'red'"
            class="ma-1"
            label
          >
            {{ signed(r.amount) }} {{ capitalize(r.type) }}/tick
          </v-chip>
        </v-chip-group>

        <!-- ───────────────── Worker slider ─────────── -->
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
import { ref, watch, computed, defineProps, defineEmits } from "vue";

/* ─────────────── Types ─────────────── */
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
}

/* ─────────────── Props / Emits ─────── */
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

/* ─────────────── Local state ───────── */
const dialog = ref(props.modelValue);
const workers = ref(
  props.sliderValues[props.building?.name.toLowerCase() || ""] ?? 0
);

/* ─────────────── Helpers ───────────── */
const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const signed = (n: number) => (n > 0 ? "+" + n : n.toString());

/* ─────────────── Watches ───────────── */
watch(
  () => props.modelValue,
  (v) => (dialog.value = v)
);
watch(dialog, (val) => emits("update:modelValue", val));

watch(
  () => props.building,
  (b) => {
    if (!b) return;
    workers.value =
      props.sliderValues[b.name.toLowerCase()] ?? (b.citizens % 10) * 10;
  }
);

/* ─────────────── Emit change ───────── */

// Emit slider updates
function updateSlider(value: number) {
  value = Math.round(value); // Just in case!
  workers.value = value;
  if (props.building) {
    emits("update-slider", props.building.name.toLowerCase(), value);
  }
}

// When "Set Citizens" is clicked
function confirmCitizens() {
  if (props.building) {
    console.log("i buildoverlay ", props.building.name.toLowerCase());
    console.log("i buildoverlay", workers.value);
    emits("set-citizens", props.building.name.toLowerCase(), workers.value);
    close();
  }
}

/* ─────────────── Close dialog ──────── */
function close() {
  dialog.value = false;
}
</script>

<style scoped>
p {
  line-height: 1.4;
}
</style>
