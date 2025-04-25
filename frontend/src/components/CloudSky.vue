<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import cloudClean from "@/assets/Cloud.png";
import cloudDirty from "@/assets/Cloud1.png";

/* --- props --- */
const props = defineProps<{ envScore: number }>();

/* --- constants --- */
const CLOUDS = 10;
const BASE_SIZE_PX = 450;
const BASE_DURATION = 30;

/* --- helpers --- */
const rand = (min: number, max: number) => Math.random() * (max - min) + min;

/* --- one-time randomised cloud data --- */
const clouds = ref<
  { top: number; width: number; delay: number; duration: number }[]
>([]);
onMounted(() => {
  clouds.value = Array.from({ length: CLOUDS }, () => ({
    top: rand(0, 35), // vh
    width: BASE_SIZE_PX * rand(0.8, 1.2),
    delay: rand(0, 10), // s
    duration: BASE_DURATION * rand(0.8, 1.5), // s
  }));
});

/* --- reactive sprite + tint --- */
const polluted = computed(() => props.envScore > 2000);
const sprite = computed(() => (polluted.value ? cloudDirty : cloudClean));
const tint = computed(() =>
  polluted.value ? "hue-rotate(120deg) saturate(180%)" : "none"
);
</script>

<template>
  <div class="sky">
    <img
      v-for="(c, i) in clouds"
      :key="i"
      :src="sprite"
      class="cloud"
      :style="{
        top: `${c.top}vh`,
        width: `${c.width}px`,
        animationDelay: `${c.delay}s`,
        animationDuration: `${c.duration}s`,
        filter: tint,
      }"
    />
  </div>
</template>

<style scoped>
.sky {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 50; /* behind Vuetify drawers/overlays (default ≥ 1100)   */
}
@keyframes drift {
  0% {
    transform: translateX(-45vw);
  }
  50% {
    transform: translateX(120vw);
  }
  100% {
    transform: translateX(-45vw);
  }
}
.cloud {
  position: absolute;
  left: 0;
  opacity: 0.92;
  animation: drift linear infinite;
}
</style>
