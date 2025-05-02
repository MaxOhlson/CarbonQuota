<script setup lang="ts">
import { ref, onMounted, onUnmounted, Static } from "vue";
import { useRouter } from "vue-router";
import GameWindow from "@/components/GameWindow.vue";
import StoreOverlay from "@/components/StoreOverlay.vue";
import BuildingOverlay from "@/components/BuildingOverlay.vue";
import MarketOverlay from '@/components/MarketOverlay.vue';
import SellMarketitemOverlay from '@/components/SellMarketitemOverlay.vue';
import type { MarketItemInfo } from "@/types";
import { getBackendIP, getUsername } from "@/utils";
// Import background music file
import backgroundMusic from "@/assets/backgroundMusic.mp3"; // Background music file

const router = useRouter();

const ownedBuildings = ref<string[]>(["sawmill", "waterpump", "steelmill"]);
const showStore = ref(false);
const showBuilding = ref(false);
const showMarket = ref(false);
const showSellMarketItem = ref(false);
const selectedBuilding = ref<{
  name: string;
  image: string;
  materials: { name: string; ratePerWorker: number }[];
} | null>(null);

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
import windturbine from "@/assets/buildings/windturbine.png";
import StatusOverlay from "@/components/StatusOverlay.vue";

function capitalize(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1);
}

const buildingImages: Record<string, string> = {
  coalplant,
  nuclearplant,
  solarfarm,
  waterpump,
  mine,
  sawmill,
  steelmill,
  windturbine,
};
// TODO: hardcoded values, should be fetched from backend
const buildingMaterials: Record<
  string,
  { name: string; ratePerWorker: number }[]
> = {
  sawmill: [{ name: "Wood", ratePerWorker: 1 }],
  waterpump: [{ name: "Water", ratePerWorker: 2 }],
  steelmill: [{ name: "Steel", ratePerWorker: 3 }],
  coalplant: [{ name: "Energy", ratePerWorker: 4 }],
  nuclearplant: [{ name: "Energy", ratePerWorker: 7 }],
  solarfarm: [{ name: "Energy", ratePerWorker: 5 }],
  windturbine: [{ name: "Energy", ratePerWorker: 5 }],
  mine: [
    { name: "Iron", ratePerWorker: 2 },
    { name: "Coal", ratePerWorker: 1 },
  ],
};

const buildingPrices: Record<string, number> = {
  coalplant: 20000,
  nuclearplant: 10000,
  solarfarm: 15000,
  waterpump: 4000,
  mine: 80000,
  sawmill: 12322,
  steelmill: 12000,
  windturbine: 70000,
};

// Open Building Overlay
function openBuilding(buildingName: string) {
  if (!showStore.value) {
    const key = buildingName.toLowerCase();

    selectedBuilding.value = {
      name: capitalize(key),
      image: buildingImages[key] || "",
      materials: buildingMaterials[key] || [],
    };

    showBuilding.value = true;
  }
}

// Handle logout
function logout() {
  socket!.send(JSON.stringify({ msgType: "logout", data: username }));
  // TODO: varför stänger vi inte denna längre?
  //socket!.close();
  router.push("/login");
}

// Handle slider value update
function updateSliderValue(buildingName: string, value: number) {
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

const errorMessage = ref("");
const errorMessageSuccess = ref(false);
const gotErrorMessage = ref(false);

// denna vill vi ska skrivas ut i sina egna utlagda sälj items
const myMarketItems = ref<MarketItemInfo[]>([]);
const globalMarketItems = ref<MarketItemInfo[]>([]);
// function removeMyMarketItem(seller: string, id: number) {
//   myMarketItems.value = myMarketItems.value.filter(
//     (item) => !(item.seller === seller && item.id === id)
//   );
// }
function removeMyMarketItem(seller: string, id: number) {
  console.log("🔍 removeMyMarketItem: trying to remove item with seller =", seller, "and id =", id);

  const before = myMarketItems.value.length;

  myMarketItems.value = myMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;

    console.log("  Checking item:", item);
    console.log("    item.seller === seller:", item.seller, "===", seller, "→", item.seller === seller);
    console.log("    item.id === id:", item.id, "===", id, "→", item.id === id);
    console.log("    Match:", match);

    return !match; // behåll bara om det inte matchar
  });

  const after = myMarketItems.value.length;
  console.log(`✅ Removed ${before - after} item(s) from myMarketItems`);
}

// function removeGlobalMarketItem(seller: string, id: number) {
//   globalMarketItems.value = globalMarketItems.value.filter(
//     (item) => !(item.seller === seller && item.id === id)
//   );
// }
function removeGlobalMarketItem(seller: string, id: number) {
  console.log("🔍 removeGlobalMarketItem: trying to remove item with seller =", seller, "and id =", id);

  const before = globalMarketItems.value.length;

  globalMarketItems.value = globalMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;

    console.log("  Checking item:", item);
    console.log("    item.seller === seller:", item.seller, "===", seller, "→", item.seller === seller);
    console.log("    item.id === id:", item.id, "===", id, "→", item.id === id);
    console.log("    Match:", match);

    return !match;
  });

  const after = globalMarketItems.value.length;
  console.log(`✅ Removed ${before - after} item(s) from globalMarketItems`);
}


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
      } else if (msg.messageType === "errorMessage") {
        errorMessageSuccess.value = msg.data.isSuccess;
        errorMessage.value = msg.data.message;
        showBuyStatus();
        // Debug print
        console.log("errorMessageSuccess", errorMessageSuccess.value);
        console.log("errorMessage", errorMessage.value);
        console.log("gotErrorMessage", gotErrorMessage.value);
      } else if (msg.messageType === "responseSellMarketItem")       {
        if(msg.data.seller === username) {
          myMarketItems.value.push(msg.data as MarketItemInfo);
          console.log("myMarketItems: ", myMarketItems.value);
        } else {
          globalMarketItems.value.push(msg.data as MarketItemInfo);
          console.log("globalMarketItems: ", globalMarketItems.value);
        }
      } else if (msg.messageType === "responseBuyMarketItem") {
        const seller = msg.data.seller;
        console.log("responseBuyMarketItem: seller: ", seller);
        const marketItemID = msg.data.marketItemID;
        console.log("responseBuyMarketItem: marketItemID: ", marketItemID);
        if (msg.data.seller === username) {
          removeMyMarketItem(seller, marketItemID);
        } else {
          removeGlobalMarketItem(seller, marketItemID);
        }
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
        quantity: quantity,
        cost: price,
      },
    })
  );
}

function buyMarketItem(item : MarketItemInfo) {
  socket?.send(
    JSON.stringify({
      messageType: "buyMarketItem",
      data: {
        seller: item.seller,
        marketItemID: item.id,
      },
    })
  );
}

function handleCitizens(buildingName: string, citizens: number) {
  console.log("sent building name: ", buildingName)
  console.log("sent amount of citizens: ", citizens)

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

onUnmounted(() => {
  socket?.close();
});

function handleGameBuildingClick(buildingId: string) {
  openBuilding(buildingId); // Reuse your open logic
}

function showBuyStatus() {
  gotErrorMessage.value = true
  setTimeout(() => {
    gotErrorMessage.value = false
  }, 3000)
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
      <StoreOverlay v-model="showStore" :status="status" :prices="buildingPrices"
        :resources="status?.privateResources || {}" @buy-building="handleBuy" />

      <!-- Market Overlay Component -->
      <MarketOverlay v-model="showMarket" :items="globalMarketItems" @buy-marketitem="buyMarketItem" />

      <!-- Sell Resources Overlay Component -->
      <SellMarketitemOverlay v-model="showSellMarketItem" :status="status" :offers="myMarketItems" @sell-marketitem="sellMarketItem" />

      <!-- Status -->
      <StatusOverlay v-if="status" :status="status" />

      <!-- Building Overlay Component -->
      <BuildingOverlay v-model="showBuilding" :building="selectedBuilding" :slider-values="buildingSliderValues"
        @update-slider="updateSliderValue" @set-citizens="handleCitizens" />
    </div>

    <!-- Error message for everything -->
    <teleport to="body">
      <div v-if="gotErrorMessage" :class="['error-message', errorMessageSuccess ? 'success' : 'error']">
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
