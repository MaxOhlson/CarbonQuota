<script setup lang="ts">
import { ref, onMounted, onUnmounted, Static } from "vue";
import { useRouter } from "vue-router";
import GameWindow from "@/components/GameWindow.vue";
import StoreOverlay from "@/components/StoreOverlay.vue";
import BuildingOverlay from "@/components/BuildingOverlay.vue";
import MarketOverlay from '@/components/MarketOverlay.vue';
import SellMarketitemOverlay from '@/components/SellMarketitemOverlay.vue';
import { getBackendIP, getUsername } from "@/utils";
// Import background music file
import backgroundMusic from "@/assets/backgroundMusic.mp3"; // Background music file

const router = useRouter();

const ownedBuildings = ref<string[]>(["sawmill", "waterpump", "steelmill"]);
const showStore = ref(false);
const showBuilding = ref(false);
const showMarket = ref(false);
const showSellMarketItem = ref(false);
const selectedBuilding = ref<{ name: string; image: string } | null>(null);

// Store slider values per building
const buildingSliderValues: Record<string, number> = {
  sawmill: 50,
  elephant: 50,
  steelmill: 50,
};

// Building images mapping
import coalplant from "@/assets/buildings/coalplant.png";
import nuclearplant from "@/assets/buildings/nuclearplant.png";
import solarfarm from "@/assets/buildings/solarfarm.png";
import waterpump from "@/assets/buildings/waterpump.png";
import mine from "@/assets/buildings/mine.png";
import sawmill from "@/assets/buildings/sawmill.png";
import steelmill from "@/assets/buildings/steelmill.png";
import windmill from "@/assets/buildings/windturbine.png";
import StatusOverlay from "@/components/StatusOverlay.vue";
const buildingImages: Record<string, string> = {
  coalplant,
  nuclearplant,
  solarfarm,
  waterpump,
  mine,
  sawmill,
  steelmill,
  windmill,
};

function capitalize(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1);
}

// Open Building Overlay
function openBuilding(buildingName: string) {
  if (!showStore.value) {
    selectedBuilding.value = {
      name: capitalize(buildingName),
      image: buildingImages[buildingName.toLowerCase()] || "",
    };
    showBuilding.value = true;
  }
}

// Handle logout
function logout() {
  socket!.send(JSON.stringify({ msgType: "logout", data: username }));
  //socket!.close();
  router.push("/login");
}

// Handle slider value update
function updateSliderValue({
  buildingName,
  value,
}: {
  buildingName: string;
  value: number;
}) {
  buildingSliderValues[buildingName] = value;
}

const backgroundMusicAudio = ref<HTMLAudioElement | null>(null);
const backendIP = getBackendIP();
let socket: WebSocket | null = null;
let username: string | null = getUsername();

const status = ref<{
  ownedBuildings: {
    name: string;
    citizens: number;
  }[];
  notOwnedBuildings: string[];
  privateResources: Record<string, number>;
  globalResources: Record<string, number>;
} | null>(null);

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`);

  socket.onopen = () => {
    if (username != null) {
      socket!.send(JSON.stringify({ messageType: "join", data: username }));
    } else {
      console.log("error username not set is null in session storage");
    }
  };

  socket.onmessage = (event: MessageEvent) => {
    try {
      const msg = JSON.parse(event.data);

      if (msg.messageType === "statusInfo") {
        status.value = msg.data;
        console.log(status.value);
      }
    } catch (err) {
      console.error("Fel vid JSON-parse eller struktur:", err);
    }
  };

  socket.onclose = () => { };

  socket.onerror = () => { };

  // Start the background music when the app is loaded
  backgroundMusicAudio.value = new Audio(backgroundMusic);
  backgroundMusicAudio.value.volume = 0.4;
  backgroundMusicAudio.value.loop = true; // Loop the music
  backgroundMusicAudio.value.play().catch((err) => {
    console.warn("Autoplay prevented:", err);
  });
});

function handleBuy(buildingName: string) {
  socket?.send(
    JSON.stringify({
      messageType: "build",
      data: buildingName,
    })
  );
}

function sellMarketItem(resource: string, quantity: number, price: number) {
  socket?.send(
    JSON.stringify({
      messageType: "addMarketItem",
      data: {
        resource: resource,
        quanity: quantity,
        cost: price,
      },
    })
  );
}
onUnmounted(() => {
  socket?.close();
});

function handleGameBuildingClick(buildingId: string) {
  openBuilding(buildingId); // Reuse your open logic
}
</script>

<template>
  <v-app>
    <!-- Main app content -->
    <div>
      <v-card flat>
        <v-layout>
          <!-- Sidebar Navigation -->
          <v-navigation-drawer expand-on-hover rail color="#3FA14F">
            <v-list>
              <v-list-item prepend-avatar="https://randomuser.me/api/portraits/women/85.jpg"
                subtitle="sandra_a88@gmailcom" title="Sandra Adams" />
            </v-list>

            <v-divider />

            <v-list density="compact" nav>
              <v-list-item prepend-icon="mdi-store" title="Store" value="store" @click="showStore = true" />
              <v-list-item prepend-icon="mdi-chart-line" title="Global Market" value="market"
                @click="showMarket = true" />
              <v-list-item prepend-icon="mdi-chart-line" title="Sell Resources" value="sellMarketItem"
                @click="showSellMarketItem = true" />

              <v-divider class="my-2" />

              <!-- Custom style for Buildings header -->
              <v-list-subheader class="custom-list-subheader">
                Buildings
              </v-list-subheader>

              <!-- When a building is clicked, open Building Overlay -->
              <v-list-item v-for="(building, index) in status?.ownedBuildings || []" :key="index"
                :title="capitalize(building.name)" :value="building" prepend-icon="mdi-home-city"
                @click="openBuilding(building.name)" />
            </v-list>

            <v-divider class="my-2" />

            <!-- Settings Menu Item -->
            <v-list-item prepend-icon="mdi-settings" title="Settings" @click="
              () => {
                /* Settings functionality */
              }
            " />

            <!-- Spacer to push logout to the bottom -->
            <v-spacer></v-spacer>

            <!-- Logout Button -->
            <v-list-item prepend-icon="mdi-logout" title="Logout" @click="logout" />
          </v-navigation-drawer>

          <!-- Game Window Component -->
          <GameWindow @building-clicked="handleGameBuildingClick" :owned-buildings="status?.ownedBuildings.map((b) => b.name.toLowerCase()) || []
            " />
        </v-layout>
      </v-card>

      <!-- Store Overlay Component -->
      <StoreOverlay v-model="showStore" :status="status" @buy-building="handleBuy" />

      <!-- Market Overlay Component -->
      <MarketOverlay v-model="showMarket" />

      <!-- Sell Resources Overlay Component -->

      <SellMarketitemOverlay v-model="showSellMarketItem" :status="status" @sell-marketitem="sellMarketItem" />

      <!-- Status -->
      <StatusOverlay v-if="status" :status="status" />

      <!-- Building Overlay Component -->
      <BuildingOverlay v-model="showBuilding" :building="selectedBuilding" :slider-values="buildingSliderValues"
        @update-slider="updateSliderValue" />
    </div>
  </v-app>
</template>

<style scoped>
.custom-list-subheader {
  color: white !important;
  font-weight: bold !important;
}
</style>
