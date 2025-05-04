<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from "vue";
import { useRouter } from "vue-router";
import GameWindow from "@/components/GameWindow.vue";
import StoreOverlay from "@/components/StoreOverlay.vue";
import BuildingOverlay from "@/components/BuildingOverlay.vue";
import MarketOverlay from "@/components/MarketOverlay.vue";
import SellMarketItemOverlay from "@/components/SellMarketItemOverlay.vue";
import StatusOverlay from "@/components/StatusOverlay.vue";
import { getBackendIP, getUsername } from "@/utils";
import { normalise } from "@/utils/resources";
import type {
  MarketItemInfo,
  RawResource,
  Resource,
  BootStrapBuilding,
  WorldStatus,
  BootStrap,
} from "@/types.ts";

interface OverlayBuilding {
  name: string;
  image: string;
  description: string;
  price: Resource[];
  tick: Resource[];
  citizens: number;
  footprint: number;
}

const bootstrap = ref<BootStrap | null>(null);
const strapByName = computed<Record<string, BootStrapBuilding>>(() =>
  Object.fromEntries(
    bootstrap.value?.strapBuildings.map((b) => [b.name.toLowerCase(), b]) ?? []
  )
);

const status = ref<WorldStatus | null>(null);
const showStore = ref(false);
const showBuilding = ref(false);
const showMarket = ref(false);
const showSellMarketItem = ref(false);
const selectedBuilding = ref<OverlayBuilding | null>(null);

const buildingSliderValues: Record<string, number> = {};

import backgroundMusic from "@/assets/backgroundMusic.mp3";
import coalplant from "@/assets/buildings/coalplant.png";
import nuclearplant from "@/assets/buildings/nuclearplant.png";
import solarfarm from "@/assets/buildings/solarfarm.png";
import waterpump from "@/assets/buildings/waterpump.png";
import mine from "@/assets/buildings/mine.png";
import sawmillPng from "@/assets/buildings/sawmill.png";
import steelmill from "@/assets/buildings/steelmill.png";
import windturbine from "@/assets/buildings/windturbine.png";
import profile from "@/assets/ProfilePicture.png";
import router from "@/router";
import { RefSymbol } from "@vue/reactivity";

const buildingImages: Record<string, string> = {
  coalplant,
  nuclearplant,
  solarfarm,
  waterpump,
  mine,
  sawmill: sawmillPng,
  steelmill,
  windturbine,
};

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
      footprint: meta.footprint,
    };

    showBuilding.value = true;
  }
}

function logout() {
  socket!.send(JSON.stringify({ msgType: "logout", data: username }));
  router.push("/login");
}

function updateSliderValue(buildingName: string, value: number) {
  buildingSliderValues[buildingName] = value;
}

const errorMessage = ref("");
const errorMessageSuccess = ref(false);
const gotErrorMessage = ref(false);

const myMarketItems = ref<MarketItemInfo[]>([]);
const globalMarketItems = ref<MarketItemInfo[]>([]);

function removeMyMarketItem(seller: string, id: number) {
  console.log(
    "🔍 removeMyMarketItem: trying to remove item with seller =",
    seller,
    "and id =",
    id
  );
  const before = myMarketItems.value.length;
  myMarketItems.value = myMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;
    console.log("  Checking item:", item);
    console.log(
      "    item.seller === seller:",
      item.seller,
      "===",
      seller,
      "→",
      item.seller === seller
    );
    console.log("    item.id === id:", item.id, "===", id, "→", item.id === id);
    console.log("    Match:", match);
    return !match;
  });
  const after = myMarketItems.value.length;
  console.log(`✅ Removed ${before - after} item(s) from myMarketItems`);
}

function removeGlobalMarketItem(seller: string, id: number) {
  console.log(
    "🔍 removeGlobalMarketItem: trying to remove item with seller =",
    seller,
    "and id =",
    id
  );
  const before = globalMarketItems.value.length;
  globalMarketItems.value = globalMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;
    console.log("  Checking item:", item);
    console.log(
      "    item.seller === seller:",
      item.seller,
      "===",
      seller,
      "→",
      item.seller === seller
    );
    console.log("    item.id === id:", item.id, "===", id, "→", item.id === id);
    console.log("    Match:", match);
    return !match;
  });
  const after = globalMarketItems.value.length;
  console.log(`✅ Removed ${before - after} item(s) from globalMarketItems`);
}

const backendIP = getBackendIP();
let socket: WebSocket | null = null;
const username = getUsername();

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
        status.value = msg.data as WorldStatus;
        console.log(status.value);
      } else if (msg.messageType === "errorMessage") {
        errorMessageSuccess.value = msg.data.isSuccess;
        errorMessage.value = msg.data.message;
        showBuyStatus();
        console.log("errorMessageSuccess", errorMessageSuccess.value);
        console.log("errorMessage", errorMessage.value);
        console.log("gotErrorMessage", gotErrorMessage.value);
      } else if (msg.messageType === "responseSellMarketItem") {
        if (msg.data.seller === username) {
          myMarketItems.value.push(msg.data as MarketItemInfo);
          console.log("myMarketItems: ", myMarketItems.value);
        } else {
          globalMarketItems.value.push(msg.data as MarketItemInfo);
          console.log("globalMarketItems: ", globalMarketItems.value);
        }
      } else if (msg.messageType === "responseBuyMarketItem") {
        const seller = msg.data.seller;
        const marketItemID = msg.data.marketItemID;
        console.log("responseBuyMarketItem: seller: ", seller);
        console.log("responseBuyMarketItem: marketItemID: ", marketItemID);
        if (seller === username) {
          removeMyMarketItem(seller, marketItemID);
        } else {
          removeGlobalMarketItem(seller, marketItemID);
        }
      } else if (msg.messageType === "static_payload") {
        // This is the join
        const boot = msg.data as BootStrap;
        bootstrap.value = boot;
        status.value = boot.worldStatus;
        globalMarketItems.value = boot.globalMarketItems;
        // NOTE: Struntar i att spara items i databasen så vill inte anävnda detta
        //  myMarketItems.value = boot.myMarketItems;
        console.log("marketItems: ", globalMarketItems.value);
        console.log("Recieved static payload");
      }
    } catch (err) {
      console.error("Fel vid JSON-parse eller struktur:", err);
    }
  };

  socket.onclose = () => {};

  socket.onerror = () => {};

  const music = new Audio(backgroundMusic);
  music.volume = 0.4;
  music.loop = true;
  music.play().catch(() => {});

  onUnmounted(() => {
    socket?.close();
    music.pause();
  });
});

function handleCitizens(buildingName: string, citizens: number) {
  console.log("sent building name: ", buildingName);
  console.log("sent amount of citizens: ", citizens);
  if (selectedBuilding.value) {
    selectedBuilding.value.citizens = citizens;
  }
  socket?.send(
    JSON.stringify({
      messageType: "setCitizens",
      data: { buildingType: buildingName, citizens },
    })
  );
}

function sellMarketItem(resource: string, quantity: number, price: number) {
  socket?.send(
    JSON.stringify({
      messageType: "addMarketItem",
      data: { resource, quantity, cost: price },
    })
  );
}

function buyMarketItem(item: MarketItemInfo) {
  socket?.send(
    JSON.stringify({
      messageType: "buyMarketItem",
      data: { seller: item.seller, marketItemID: item.id },
    })
  );
}

function handleBuy(buildingName: string) {
  socket?.send(JSON.stringify({ messageType: "build", data: buildingName }));
}

function showBuyStatus() {
  gotErrorMessage.value = true;
  setTimeout(() => (gotErrorMessage.value = false), 3000);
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
          <v-navigation-drawer
            app
            permanent
            width="165"
            color="#3FA14F"
            elevation="4"
            clipped
            class="sidebar"
          >
            <!-- User Info -->
            <v-list dense nav class="pa-2">
              <v-list-item
                :prepend-avatar="profile"
                :title="username ?? 'Guest'"
                class="pl-0 text-subtitle-1"
              />
            </v-list>

            <v-divider />

            <!-- Main Menu Items -->
            <v-list dense nav class="pa-2 flex-grow-1">
              <v-list-subheader
                class="custom-list-subheader pl-0"
                style="font-size: 1rem; margin-left: 10px"
              >
                Market Place
              </v-list-subheader>
              <v-list-item
                style="margin-left: 20px"
                title="Store"
                @click="showStore = true"
                class="pl-0"
                justify-start
              />
              <v-list-item
                style="margin-left: 20px"
                title="Global Market"
                @click="showMarket = true"
                class="pl-0"
                justify-start
              />
              <v-list-item
                style="margin-left: 20px"
                title="Sell Resources"
                @click="showSellMarketItem = true"
                class="pl-0"
                justify-start
              />

              <v-divider class="my-2" />

              <v-list-subheader
                class="custom-list-subheader pl-0"
                style="font-size: 1rem; margin-left: 10px"
              >
                Buildings
              </v-list-subheader>

              <v-list-item
                style="margin-left: 20px"
                v-for="b in status?.ownedBuildings || []"
                :key="b.name"
                :title="capitalize(b.name)"
                @click="openBuilding(b.name)"
                class="pl-0"
                justify-start
              />
            </v-list>

            <template v-slot:append>
              <div class="pa-2" style="color: white">
                <v-btn
                  block
                  @click="logout"
                  style="background-color: green; font-size: 1rem; pl-0"
                >
                  Logout
                </v-btn>
              </div>
            </template>
          </v-navigation-drawer>
          <GameWindow
            :owned-buildings="
              status?.ownedBuildings.map((b) => b.name.toLowerCase()) || []
            "
            @building-clicked="handleGameBuildingClick"
          />
        </v-layout>
      </v-card>

      <MarketOverlay
        v-model="showMarket"
        :items="globalMarketItems"
        @buy-marketitem="buyMarketItem"
      />
      <SellMarketItemOverlay
        v-model="showSellMarketItem"
        :status="status"
        :offers="myMarketItems"
        @sell-marketitem="sellMarketItem"
      />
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
