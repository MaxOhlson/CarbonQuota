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

      <!-- ☁️ CLOUDS (traverse sky) -->
      <div class="clouds">
        <img
          v-for="(c, i) in clouds"
          :key="i"
          :src="cloudSrc"
          class="cloud"
          :style="{
            top: c.top,
            animationDuration: c.duration + 's',
            animationDelay: c.delay + 's',
            width: c.size + '%',
            filter: cloudFilter,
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
import { ref, computed, watchEffect } from "vue";
import StatusOverlay from "./StatusOverlay.vue";
import bg from "@/assets/island.png";
import cloud from "@/assets/Cloud.png";
import cloudtoxic from "@/assets/cloudtoxic.png";

// building sounds
import coalSound from "@/assets/buildings/soundFX/coalplant.mp3";
import nuclearSound from "@/assets/buildings/soundFX/nuclear.mp3";
import solarSound from "@/assets/buildings/soundFX/solar.mp3";
import waterSound from "@/assets/buildings/soundFX/waterwork.mp3";
import mineSound from "@/assets/buildings/soundFX/mine.mp3";
import sawmillSound from "@/assets/buildings/soundFX/sawmil.mp3";
import steelmillSound from "@/assets/buildings/soundFX/steelmil.wav";
import windturbineSound from "@/assets/buildings/soundFX/winturbine.mp3";

// building images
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
  { id: "waterpump", x: "63%", y: "47%", image: waterpump, w: 110, h: 110 },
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
  { id: "forestdome", x: "52%", y: "28%", image: forestdome, w: 120, h: 120 },
];

const clouds = ref([
  { top: "-20%", duration: 80, delay: 0, size: 30 },
  { top: "-15%", duration: 100, delay: 10, size: 25 },
  { top: "-10%", duration: 90, delay: 20, size: 27 },
  { top: "-5%", duration: 110, delay: 30, size: 22 },
  { top: "0%", duration: 95, delay: 40, size: 28 },
  { top: "-18%", duration: 120, delay: 50, size: 24 },
  { top: "-12%", duration: 85, delay: 60, size: 23 },
  { top: "-8%", duration: 105, delay: 70, size: 26 },
  { top: "-6%", duration: 115, delay: 80, size: 29 },
  { top: "-14%", duration: 100, delay: 90, size: 21 },
  { top: "-16%", duration: 90, delay: 100, size: 32 },
  { top: "-4%", duration: 130, delay: 110, size: 20 },
]);

const props = defineProps<{
  ownedBuildings: string[];
  status: {
    privateResources: Record<string, number>;
    globalResources: Record<string, number>;
  } | null;
}>();
const emit = defineEmits<{
  (e: "building-clicked", buildingId: string): void;
}>();

const carbon = computed(() => {
  const res = props.status?.privateResources;
  if (!res) return 0;
  // try lowercase key first, then capitalized
  return res["carbonfootprint"] ?? res["CarbonFootprint"] ?? 0;
});
//watchEffect(() => console.log("🔷 carbonfootprint =", carbon.value));
watchEffect(() => {
  console.log("🔍 ownedBuildings:", props.ownedBuildings);
  console.log("🧱 byggnadsid:", buildings.map(b => b.id.replace(/[-\s]/g, "").toLowerCase()));
});

const cloudSrc = computed(() => (carbon.value >= 300000 ? cloudtoxic : cloud));
const cloudFilter = computed(() => {
  const c = carbon.value;
  if (c <= 0 || c >= 300000) return "none";

  const pct = Math.min(c / 100000, 1);
  const hue = pct * 60; // 0→90° (grön)
  const saturation = 1 + pct * 20; // 1→21× mättnad
  const contrast = 1 + pct * 2; // 1→3× kontrast
  const brightness = 1 - pct * 0.3; // 1→0.7 ljusstyrka

  // Viktigt: saturate först så att hue-rotate får något att rotera
  return [
    `saturate(${saturation})`,
    `hue-rotate(${hue}deg)`,
    `contrast(${contrast})`,
    `brightness(${brightness})`,
  ].join(" ");
});

const visibleBuildings = computed(() => {
  const owned = props.ownedBuildings ?? [];
  return buildings.filter((b) =>
    owned.includes(b.id.replace(/[-\s]/g, "").toLowerCase())
  );
});

function onBuildingClick(id: string) {
  const key = id.replace(/[-\s]/g, "").toLowerCase();
  const sound = buildingSounds[key];
  if (sound) new Audio(sound).play();
  emit("building-clicked", key);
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
  z-index: 1;
}

/* Clouds container now shows full clouds, no cropping */
.clouds {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 120vh;
  overflow: visible;
  pointer-events: none;
  z-index: 4;
}
.cloud {
  position: absolute;
  left: -150%;
  opacity: 0.8;
  animation: moveCloud linear infinite;
}
@keyframes moveCloud {
  from {
    left: -150%;
  }
  to {
    left: 125%;
  }
}

.building {
  position: absolute;
  transform: translate(-50%, -50%);
  cursor: pointer;
  pointer-events: auto;
  z-index: 3;
}
.building-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
</style>
