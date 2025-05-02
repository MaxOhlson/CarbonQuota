<template>
  <v-dialog
    v-model="dialog"
    persistent
    max-width="840"
    transition="dialog-bottom-transition"
    @click:outside="close"
  >
    <v-card elevation="4">
      <!-- ───── Toolbar ───── -->
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>Store</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close"><v-icon>mdi-close</v-icon></v-btn>
      </v-toolbar>

      <v-container fluid>
        <v-row dense>
          <v-col
            v-for="b in storeItems"
            :key="b.name"
            cols="12"
            sm="6"
            md="4"
            lg="3"
          >
            <v-card class="pa-4" hover @click="toggle(b.name)">
              <v-img
                :src="getImageUrl(b.name)"
                height="150"
                class="mb-4 rounded-lg elevation-2"
              />

              <div class="d-flex align-center justify-between mb-2">
                <h3 class="mb-0">{{ capitalize(b.name) }}</h3>
                <v-icon>{{
                  isExpanded(b.name) ? "mdi-chevron-up" : "mdi-chevron-down"
                }}</v-icon>
              </div>

              <!-- ============ Collapsible details ============ -->
              <v-expand-transition>
                <div v-if="isExpanded(b.name)">
                  <p class="text-body-2 mb-3">{{ b.description }}</p>

                  <!-- Citizens requirement -->
                  <v-alert v-if="b.citizens" type="info" dense class="mb-3">
                    Needs {{ b.citizens }} citizens to run at 100 %.
                  </v-alert>

                  <!-- Price chips -->
                  <template v-if="priceMap.get(b.name)?.length">
                    <v-divider class="my-3" />
                    <h4 class="mb-1">Build Cost</h4>
                    <v-chip-group column class="mb-3">
                      <v-chip
                        v-for="(r, i) in priceMap.get(b.name)"
                        :key="'price' + i"
                        label
                      >
                        {{ r.amount }} × {{ capitalize(r.type) }}
                      </v-chip>
                    </v-chip-group>
                  </template>

                  <!-- Tick Δ chips -->
                  <template v-if="tickMap.get(b.name)?.length">
                    <v-divider class="my-3" />
                    <h4 class="mb-1">Tick Δ</h4>
                    <v-chip-group column class="mb-3">
                      <v-chip
                        v-for="(r, i) in tickMap.get(b.name)"
                        :key="'tick' + i"
                        :color="r.amount >= 0 ? 'green' : 'red'"
                        label
                      >
                        {{ signed(r.amount) }} {{ capitalize(r.type) }}/tick
                      </v-chip>
                    </v-chip-group>
                  </template>
                </div>
              </v-expand-transition>

              <v-btn
                color="primary"
                block
                class="mt-2"
                @click.stop="buy(b.name)"
              >
                Buy
              </v-btn>
            </v-card>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed, defineProps, defineEmits } from "vue";
import { normalise } from "@/utils/resources";
import type { RawResource, Resource } from "@/types";

/* ───── Incoming props ───── */
const props = defineProps<{
  modelValue: boolean;
  status: { notOwnedBuildings: string[] } | null;
  strapByName: Record<
    string,
    {
      citizens: number;
      name: string;
      description: string;
      price: RawResource[];
      resources: RawResource[];
    }
  >;
}>();
const emit = defineEmits(["update:modelValue", "buy-building"]);

/* ───── Dialog state ───── */
const dialog = ref(props.modelValue);
watch(
  () => props.modelValue,
  (v) => (dialog.value = v)
);
watch(dialog, (v) => emit("update:modelValue", v));

/* ───── Helpers ───── */
const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const signed = (n: number) => (n > 0 ? "+" + n : n.toString());

/* ───── Expand state ───── */
const expanded = ref<Set<string>>(new Set());
const toggle = (name: string) => {
  const set = expanded.value;
  set.has(name) ? set.delete(name) : set.add(name);
};
const isExpanded = (name: string) => expanded.value.has(name);

/* ───── Derived data ───── */
const storeItems = computed(() =>
  (props.status?.notOwnedBuildings || [])
    .map((n) => props.strapByName[n.toLowerCase()])
    .filter(Boolean)
);

const priceMap = computed(() => {
  const m = new Map<string, Resource[]>();
  storeItems.value.forEach((b) => m.set(b.name, normalise(b.price)));
  return m;
});

const tickMap = computed(() => {
  const m = new Map<string, Resource[]>();
  storeItems.value.forEach((b) => m.set(b.name, normalise(b.resources)));
  return m;
});

/* ───── Actions ───── */
const close = () => {
  dialog.value = false;
};
const getImageUrl = (name: string) =>
  new URL(`../assets/buildings/${name.toLowerCase()}.png`, import.meta.url)
    .href;
const buy = (name: string) => emit("buy-building", name);
</script>

<style scoped>
p {
  line-height: 1.4;
}
</style>
