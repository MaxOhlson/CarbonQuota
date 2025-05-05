<template>
  <v-main class="game-window">
    <!-- 🌊 BACKGROUND WATER (FULLSCREEN) -->
    <video class="water-background" autoplay muted loop playsinline>
      <source src="@/assets/backgroundWater.mp4" type="video/mp4" />
      Your browser does not support the video tag.
    </video>
    <div class="game-content">
      <!-- 🏝 ISLAND (overlayed on water) -->
      <img :src="bg" alt="Background" class="background-img" />

      <!-- ☁️ CLOUDS (slowly traverse) -->
      <div class="clouds">
        <img
          v-for="(c, i) in clouds"
          :key="i"
          :src="cloud"
          class="cloud"
          :style="{
            top: c.top,
            animationDuration: c.duration + 's',
            animationDelay: c.delay + 's',
          }"
        />
      </div>

      <!-- 🏗 BUILDINGS (overlayed on island) -->
      <div class="buildings">
        <div
          v-for="b in visibleBuildings"
          :key="b.id"
          class="building"
          :style="{
            top: b.y,
            left: b.x,
            width: b.w + 'px',
            height: b.h + 'px',
          }"
          @click="onBuildingClick(b.id)"
        >
          <img :src="b.image" alt="building" class="building-img" />
        </div>
      </div>
    </div>
  </v-main>
</template>

<script setup lang="ts">
import bg from "@/assets/island.png";
import backgroundWater from "@/assets/backgroundWater.png";
import cloud from "@/assets/Cloud.png";

import coalSound from "@/assets/buildings/soundFX/coalplant.mp3";
import nuclearSound from "@/assets/buildings/soundFX/nuclear.mp3";
import solarSound from "@/assets/buildings/soundFX/solar.mp3";
import waterSound from "@/assets/buildings/soundFX/waterwork.mp3";
import mineSound from "@/assets/buildings/soundFX/mine.mp3";
import sawmillSound from "@/assets/buildings/soundFX/sawmil.mp3";
import steelmillSound from "@/assets/buildings/soundFX/steelmil.wav";
import windturbineSound from "@/assets/buildings/soundFX/winturbine.mp3";
const buildingSounds: Record<string, string> = {
  coalplant: coalSound,
  nuclearplant: nuclearSound,
  solarfarm: solarSound,
  waterpump: waterSound,
  mine: mineSound,
  sawmill: sawmillSound,
  steelmill: steelmillSound,
  windturbine: windturbineSound,
  recyclecenter: steelmillSound,
  forestdome: windturbineSound,
};

import coalplant from "@/assets/buildings/coalplant.png";
import nuclearplant from "@/assets/buildings/nuclearplant.png";
import solarfarm from "@/assets/buildings/solarfarm.png";
import waterpump from "@/assets/buildings/waterpump.png";
import mine from "@/assets/buildings/mine.png";
import sawmill from "@/assets/buildings/sawmill.png";
import steelmill from "@/assets/buildings/steelmill.png";
import windturbine from "@/assets/buildings/windturbine.png";
import recyclecenter from "@/assets/buildings/recyclecenter.png";
import forestdome from "@/assets/buildings/forestdome.png";
import { computed, ref } from "vue";

const buildings = [
  { id: "coal-plant", x: "31%", y: "53%", image: coalplant, w: 180, h: 180 },
  {
    id: "nuclear-plant",
    x: "56%",
    y: "51%",
    image: nuclearplant,
    w: 180,
    h: 180,
  },
  { id: "solar-farm", x: "50%", y: "75%", image: solarfarm, w: 150, h: 150 },
  { id: "water-pump", x: "73%", y: "47%", image: waterpump, w: 90, h: 90 },
  { id: "mine", x: "40%", y: "41%", image: mine, w: 100, h: 100 },
  { id: "sawmill", x: "45%", y: "25%", image: sawmill, w: 125, h: 125 },
  { id: "steelmill", x: "46%", y: "38%", image: steelmill, w: 120, h: 120 },
  { id: "windturbine", x: "65%", y: "68%", image: windturbine, w: 100, h: 100 },
  {
    id: "recyclecenter",
    x: "40%",
    y: "68%",
    image: recyclecenter,
    w: 140,
    h: 140,
  },
  {
    id: "forestdome",
    x: "52%",
    y: "28%",
    image: forestdome,
    w: 120,
    h: 120,
  },
];

// CLOUDS CONFIGURATION
const clouds = ref([
  { top: "3%", duration: 80, delay: 0 },
  { top: "8%", duration: 100, delay: 20 },
  { top: "13%", duration: 90, delay: 40 },
  { top: "18%", duration: 110, delay: 60 },
  { top: "23%", duration: 120, delay: 80 },
  { top: "28%", duration: 85, delay: 100 },
]);

const emit = defineEmits<{
  (e: "building-clicked", buildingId: string): void;
}>();

const props = defineProps<{
  ownedBuildings: string[];
}>();

const visibleBuildings = computed(() =>
  buildings.filter((b) => {
    const id = b.id.replace(/[-\s]/g, "").toLowerCase();
    return props.ownedBuildings.includes(id);
  })
);

function onBuildingClick(id: string) {
  const key = id.replace(/[-\s]/g, "").toLowerCase();
  const soundPath = buildingSounds[key];
  if (soundPath) {
    const audio = new Audio(soundPath);
    audio.volume = 0.5;
    audio.play();
  }

  emit("building-clicked", key); // 👈 Emit normalized building id
}
</script>

<style scoped>
.game-window {
  height: 100vh;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

.game-content {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.background-img {
  max-width: 69%;
  max-height: 69%;
  object-fit: contain;
  margin-bottom: 2rem;
  pointer-events: none;
  position: relative;
}

.building {
  position: absolute;
  width: 50px;
  height: 50px;
  cursor: pointer;
  pointer-events: auto;
  z-index: 3;
  transform: translate(-50%, -50%);
}

.building-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.water-background {
  position: absolute;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  object-fit: cover;
  z-index: 0;
  pointer-events: none;
}

/* 🌥 Clouds overlay */
.clouds {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  overflow: hidden;
  z-index: 4;
}
.cloud {
  position: absolute;
  left: -250px;
  width: 250px;
  opacity: 0.7;
  animation-name: moveCloud;
  animation-timing-function: linear;
  animation-iteration-count: infinite;
}
@keyframes moveCloud {
  from {
    transform: translateX(0);
  }
  to {
    transform: translateX(120vw);
  }
}
</style>
