<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from "vue";
import { useRouter } from "vue-router";
import GameWindow from "@/components/GameWindow.vue";
import StoreOverlay from "@/components/StoreOverlay.vue";
import BuildingOverlay from "@/components/BuildingOverlay.vue";
import StatusOverlay from "@/components/StatusOverlay.vue";
import { getBackendIP, getUsername } from "@/utils";
import { normalise } from "@/utils/resources";
import type {
  RawResource,
  Resource,
  BootStrapBuilding,
  WorldStatus,
  BootStrap,
} from "@/types";

/* ───── Overlay‑specific type ──────────────────────────────── */
interface OverlayBuilding {
  name: string;
  image: string;
  description: string;
  price: Resource[];
  tick: Resource[];
  citizens: number;
}

/* ───── Reactive state ─────────────────────────────────────── */
const bootstrap = ref<BootStrap | null>(null);
const strapByName = computed<Record<string, BootStrapBuilding>>(() =>
  Object.fromEntries(
    bootstrap.value?.strapBuildings.map((b) => [b.name.toLowerCase(), b]) ?? []
  )
);

const status = ref<WorldStatus | null>(null);
const showStore = ref(false);
const showBuilding = ref(false);
const selectedBuilding = ref<OverlayBuilding | null>(null);

// store client‑side slider positions per building
const buildingSliderValues: Record<string, number> = {};

/* ───── Static assets ──────────────────────────────────────── */
import backgroundMusic from "@/assets/backgroundMusic.mp3";
import coalplant from "@/assets/buildings/coalplant.png";
import nuclearplant from "@/assets/buildings/nuclearplant.png";
import solarfarm from "@/assets/buildings/solarfarm.png";
import waterpump from "@/assets/buildings/waterpump.png";
import mine from "@/assets/buildings/mine.png";
import sawmillPng from "@/assets/buildings/sawmill.png";
import steelmill from "@/assets/buildings/steelmill.png";
import windmill from "@/assets/buildings/windturbine.png";
import router from "@/router";

const buildingImages: Record<string, string> = {
  coalplant,
  nuclearplant,
  solarfarm,
  waterpump,
  mine,
  sawmill: sawmillPng,
  steelmill,
  windmill,
};

/* ───── Helpers ────────────────────────────────────────────── */
const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

function openBuilding(buildingName: string) {
  const key = buildingName.toLowerCase();
  const meta = strapByName.value[key];
  console.log("building key" + key);
  console.log(meta);

  if (!showStore.value && meta) {
    selectedBuilding.value = {
      name: capitalize(meta.name),
      image: buildingImages[key] ?? "",
      description: meta.description,
      price: normalise(meta.price),
      tick: normalise(meta.resources),
      citizens: meta.citizens,
    };
    showBuilding.value = true;
  }
}

function handleCitizens(buildingName: string, citizens: number) {
  console.log("sent building name: ", buildingName);
  console.log("sent amount of citizens: ", citizens);

  socket?.send(
    JSON.stringify({
      messageType: "setCitizens",
      data: {
        buildingType: buildingName,
        citizens: citizens,
      },
    })
  );
}

function updateSliderValue(buildingName: string, value: number) {
  buildingSliderValues[buildingName] = value;
}

/* ───── WebSocket setup ────────────────────────────────────── */
const backendIP = getBackendIP();
let socket: WebSocket | null = null;
const username = getUsername();

const errorMessage = ref("");
const errorMessageSuccess = ref(false);
const gotErrorMessage = ref(false);

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`);

  socket.addEventListener("open", () => {
    if (username) {
      socket!.send(JSON.stringify({ messageType: "join", data: username }));
    }
  });

  socket.addEventListener("message", (e) => {
    try {
      const msg = JSON.parse(e.data);

      switch (msg.messageType) {
        case "static_payload": {
          const boot = msg.data as BootStrap;
          bootstrap.value = boot;
          status.value = boot.worldStatus;
          console.log("Recieved static payload");
          break;
        }
        case "statusInfo":
          status.value = msg.data as WorldStatus;
          console.log("Recieved dynamic payload");
          break;
        case "errorMessage":
          errorMessageSuccess.value = msg.data.isSuccess;
          errorMessage.value = msg.data.message;
          showBuyStatus();
          break;
      }
    } catch (err) {
      console.error("Bad JSON:", err);
    }
  });

  /* background music */
  const music = new Audio(backgroundMusic);
  music.volume = 0.4;
  music.loop = true;
  music.play().catch(() => {});

  onUnmounted(() => {
    socket?.close();
    music.pause();
  });
});

function handleBuy(buildingName: string) {
  socket?.send(JSON.stringify({ messageType: "build", data: buildingName }));
}

function showBuyStatus() {
  gotErrorMessage.value = true;
  setTimeout(() => (gotErrorMessage.value = false), 3_000);
}

function logout() {
  socket?.send(JSON.stringify({ msgType: "logout", data: username }));
  router.push("/login");
}

function handleGameBuildingClick(id: string) {
  openBuilding(id);
}
</script>

<template>
  <v-app>
    <div>
      <v-card flat>
        <v-layout>
          <!-- ───── Sidebar ───── -->
          <v-navigation-drawer expand-on-hover rail color="#3FA14F">
            <!-- top user avatar / info -->
            <v-list>
              <v-list-item
                prepend-avatar="https://randomuser.me/api/portraits/women/85.jpg"
                subtitle="sandra_a88@gmail.com"
                title="Sandra Adams"
              />
            </v-list>
            <v-divider />

            <!-- menu -->
            <v-list density="compact" nav>
              <v-list-item
                prepend-icon="mdi-store"
                title="Store"
                @click="showStore = true"
              />
              <v-divider class="my-2" />
              <v-list-subheader class="custom-list-subheader">
                Buildings
              </v-list-subheader>
              <v-list-item
                v-for="b in status?.ownedBuildings || []"
                :key="b.name"
                :title="capitalize(b.name)"
                prepend-icon="mdi-home-city"
                @click="openBuilding(b.name)"
              />
            </v-list>

            <v-divider class="my-2" />
            <v-list-item prepend-icon="mdi-settings" title="Settings" />
            <v-spacer />
            <v-list-item
              prepend-icon="mdi-logout"
              title="Logout"
              @click="logout"
            />
          </v-navigation-drawer>

          <!-- ───── Main viewport ───── -->
          <GameWindow
            :owned-buildings="
              status?.ownedBuildings.map((b) => b.name.toLowerCase()) || []
            "
            @building-clicked="handleGameBuildingClick"
          />
        </v-layout>
      </v-card>

      <StoreOverlay
        v-model="showStore"
        :status="status"
        :strap-by-name="strapByName"
        @buy-building="handleBuy"
      />

      <StatusOverlay v-if="status" :status="status" />

      <BuildingOverlay
        v-model="showBuilding"
        :building="selectedBuilding"
        :slider-values="buildingSliderValues"
        @update-slider="updateSliderValue"
        @set-citizens="handleCitizens"
      />
    </div>

    <!-- Error message for everything -->
    <teleport to="body">
      <div
        v-if="gotErrorMessage"
        :class="['error-message', errorMessageSuccess ? 'success' : 'error']"
      >
        <p>{{ errorMessage }}</p>
      </div>
    </teleport>
  </v-app>
</template>

<style scoped>
.custom-list-subheader {
  color: white !important;
  font-weight: bold !important;
}

.error-message {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  color: white;
  padding: 12px 20px;
  border-radius: 10px;
  font-weight: bold;
  z-index: 99999;
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.2);
  opacity: 1;
  transition: opacity 0.5s ease-in-out;
}

.success {
  background-color: #3fa14f;
}

.error {
  background-color: #e53935;
}
</style>
