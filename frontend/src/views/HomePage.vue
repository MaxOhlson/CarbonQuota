<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, nextTick } from "vue";
import { useRouter } from "vue-router";
import GameWindow from "@/components/GameWindow.vue";
import StoreOverlay from "@/components/StoreOverlay.vue";
import HonorBar from "@/components/HonorbarOverlay.vue";
import BuildingOverlay from "@/components/BuildingOverlay.vue";
import MarketOverlay from "@/components/MarketOverlay.vue";
import SellMarketItemOverlay from "@/components/SellMarketItemOverlay.vue";
import StatusOverlay from "@/components/StatusOverlay.vue";
import GlobalEnvironment from "@/components/GlobalEnvironment.vue";
import LeaderboardOverlay from "@/components/LeaderboardOverlay.vue";
import SellToSystemOverlay from "@/components/SellToSystemOverlay.vue";
import ChatOverlay from "@/components/ChatOverlay.vue";
import TutorialOverlay from "@/components/TutorialOverlay.vue";
import OtherCityViewOverlay from "@/components/OtherCityViewOverlay.vue";
import { getBackendIP, getUsername } from "@/utils";
import { normalise, sortPrivateResources } from "@/utils/resources";
import { websocketSendMessage } from "@/utils/websocket";

import backgroundMusic from "@/assets/backgroundMusic.mp3";
import coalplant from "@/assets/buildings/coalplant.png";
import nuclearplant from "@/assets/buildings/nuclearplant.png";
import solarfarm from "@/assets/buildings/solarfarm.png";
import waterpump from "@/assets/buildings/waterpump.png";
import mine from "@/assets/buildings/mine.png";
import sawmillPng from "@/assets/buildings/sawmill.png";
import steelmill from "@/assets/buildings/steelmill.png";
import windturbine from "@/assets/buildings/windturbine.png";
import recyclecenter from "@/assets/buildings/recyclecenter.png";
import forestdome from "@/assets/buildings/forestdome.png";
import plane from "@/assets/plane.png";

import profile from "@/assets/ProfilePicture.png";
import router from "@/router";
import { RefSymbol } from "@vue/reactivity";

import type {
  MarketItemInfo,
  RawResource,
  Resource,
  BootStrapBuilding,
  WorldStatus,
  BootStrap,
  OverlayBuilding,
  ChatMessage,
} from "@/types.ts";

const buildingImages: Record<string, string> = {
  coalplant,
  nuclearplant,
  solarfarm,
  waterpump,
  mine,
  sawmill: sawmillPng,
  steelmill,
  windturbine,
  recyclecenter,
  forestdome,
};

////// Bootstrap data is the initial data sent from the server, only once at join ///////
const bootstrap = ref<BootStrap | null>(null);
const strapByName = computed<Record<string, BootStrapBuilding>>(() =>
  Object.fromEntries(
    bootstrap.value?.strapBuildings.map((b) => [b.name.toLowerCase(), b]) ?? []
  )
);

const honorLevel = computed(() => status.value?.honor.honorLevel ?? 1);
const status = ref<WorldStatus | null>(null);

// deciding which overlay to show
const visitingOtherCityView = ref(false)
const visitedCityStatus = ref<WorldStatus | null>(null)

////// Boolean values for showing overlays //////
const showStore = ref(false);
const showBuilding = ref(false);
const showLeaderboard = ref(false);
const showMarket = ref(false);
const showSellMarketItem = ref(false);
const showSellToSystem = ref(false);
const showChat = ref(false);
const chatOverlayRef = ref();
const showTutorial = ref(false);

////// Helper function //////
const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

////// Handles building click/view //////
const buildingSliderValues: Record<string, number> = {};
const selectedBuilding = ref<OverlayBuilding | null>(null);

function handleGameBuildingClick(id: string) {
  openBuilding(id);
}

function openBuilding(buildingName: string) {
  const key = buildingName.toLowerCase();
  const meta = strapByName.value[key];
  if (meta) {
    selectedBuilding.value = {
      name: capitalize(meta.name),
      image: buildingImages[key] || "",
      description: meta.description,
      price: normalise(meta.price),
      tick: normalise(meta.resources),
      citizens: meta.citizens,
      footprint: meta.footprint,
    };
    showBuilding.value = true;
  }
}

function updateSliderValue(buildingName: string, value: number) {
  buildingSliderValues[buildingName] = value;
  console.log(`[Home] sliderValues['${buildingName}'] = ${value}`);
}
// used for updating the slider values based on the status struct at each tick
function updateBuildingSliderValues(ownedBuildings: { name: string; citizens: number }[]) {
  ownedBuildings.forEach((building) => {
    updateSliderValue(building.name, building.citizens);
  });
}

////// Showing error message ///////
const errorMessage = ref("");
const errorMessageSuccess = ref(false);
const gotErrorMessage = ref(false);

function ShowErrorMessage() {
  gotErrorMessage.value = true;
  setTimeout(() => (gotErrorMessage.value = false), 3000);
}

////// Visit a other city //////
function visitOtherCity(usernameVisitCity: string) {
  websocketSendMessage(socket, "visitCity", {
    username: username,
    cityName: usernameVisitCity,
  })
  visitingOtherCityView.value = true
}
function leaveVisitedCity() {
  visitingOtherCityView.value = false
  visitedCityStatus.value = null
}



////// Handling Market //////
const myMarketItems = ref<MarketItemInfo[]>([]);
const globalMarketItems = ref<MarketItemInfo[]>([]);

function removeMyMarketItem(seller: string, id: number) {
  myMarketItems.value = myMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;
    return !match;
  });
}

function removeGlobalMarketItem(seller: string, id: number) {
  globalMarketItems.value = globalMarketItems.value.filter((item) => {
    const match = item.seller === seller && item.id === id;
    return !match;
  });
}

// sending to backend
function sellMarketItem(resource: string, quantity: number, price: number, honorLevel: number) {
  websocketSendMessage(socket, "addMarketItem",
    {
      resource: resource,
      quantity: quantity,
      cost: price,
      honorLevel: honorLevel,
    }
  );
}

function removeMarketItem(offer: MarketItemInfo) {
  websocketSendMessage(socket, "removeMarketItem", { seller: offer.seller, marketItemID: offer.id });
}

function buyMarketItem(item: MarketItemInfo) {
  websocketSendMessage(socket, "buyMarketItem", { seller: item.seller, marketItemID: item.id });
}

// all the values for resources used in sellToSystem overlay
const resourceValues = ref<Record<string, number>>({});

function sellToSystem(resource: string, quantity: number) {
  websocketSendMessage(socket, "sellToSystem", { resource: resource, quantity: quantity });
}

////// Send out buy and set citizens to backend //////
function handleCitizens(buildingName: string, citizens: number) {
  websocketSendMessage(socket, "setCitizens", { buildingType: buildingName, citizens });
}

function handleBuy(buildingName: string) {
  websocketSendMessage(socket, "build", buildingName);
}

////// Send logout message //////
function logout() {
  websocketSendMessage(socket, "logout", username);
  socket?.close();
  router.push("/login");
}

////// Send chat message //////
function sendChatMessage(sender: string | null, receiver: string | null, content: string) {
  websocketSendMessage(socket, "chatMessage", {
    sender,
    receiver,
    content,
  });
}

////// For showing message if citizens got thrown out of building //////
let prevTickOwnedBuildings: { name: string; citizens: number }[] = [];

function checkForCitizenChanges() {
  if (status.value) {
    const currentOwnedBuildings = status.value.ownedBuildings;
    let message = "All citizens left from buildings: ";
    let changeDetected = false;

    currentOwnedBuildings.forEach((building) => {
      const prevBuilding = prevTickOwnedBuildings.find((b) => b.name === building.name);
      if (prevBuilding && prevBuilding.citizens !== building.citizens && building.citizens === 0) {
        console.log(`Citizens were thrown out of ${building.name}`);
        message += `${building.name}, `;
        changeDetected = true;
      }
    });

    if (changeDetected) {
      errorMessageSuccess.value = false;
      errorMessage.value = message.slice(0, -2); // Remove the last comma and space
      ShowErrorMessage();
    }

    prevTickOwnedBuildings = [...currentOwnedBuildings];
  }
}

////// Sorting resources into these lists for StatusOverlay, at each status update ///////
const cityResources = ref<Record<string, number>>({});
const limitedResources = ref<Record<string, number>>({});
const climateResources = ref<Record<string, number>>({});

////// Handling WebSocket //////
const backendIP = getBackendIP();
let socket: WebSocket | null = null;
const username = getUsername();

onMounted(() => {
  socket = new WebSocket(`ws://${backendIP}/ws`);

  socket.onopen = () => {
    if (username != null) {
      websocketSendMessage(socket, "join", username);
    } else {
      console.log("error username not set in session storage");
    }
  };

  socket.onmessage = (event: MessageEvent) => {
    try {
      const msg = JSON.parse(event.data);

      switch (msg.messageType) {
        case "statusInfo":
          status.value = msg.data as WorldStatus;
          updateBuildingSliderValues(status.value.ownedBuildings);
          checkForCitizenChanges();

          const sorted = sortPrivateResources(status.value.privateResources);
          cityResources.value = sorted.cityResources;
          limitedResources.value = sorted.limitedResources;
          climateResources.value = sorted.climateResources;

          console.log(status.value);
          console.log("honorLevel", status.value.honor.honorLevel);
          break;

        case "errorMessage":
          errorMessageSuccess.value = msg.data.isSuccess;
          errorMessage.value = msg.data.message;
          ShowErrorMessage();
          console.log("errorMessage", errorMessage.value);
          break;

        case "chatMessage":
          const chatMessage = msg.data as ChatMessage;
          chatOverlayRef.value?.addMessage(chatMessage);
          break;

        case "responseSellMarketItem":
          console.log("responseSellMarketItem: ", msg.data);
          if (msg.data.seller === username) {
            myMarketItems.value.push(msg.data as MarketItemInfo);
          } else {
            globalMarketItems.value.push(msg.data as MarketItemInfo);
          }
          break;

        case "responseBuyMarketItem":
          if (msg.data.seller === username) {
            removeMyMarketItem(msg.data.seller, msg.data.marketItemID);
          } else {
            removeGlobalMarketItem(msg.data.seller, msg.data.marketItemID);
          }
          break;

        case "static_payload":
          const boot = msg.data as BootStrap;
          bootstrap.value = boot;
          status.value = boot.worldStatus;
          globalMarketItems.value = boot.globalMarketItems ?? [];
          myMarketItems.value = boot.myMarketItems ?? [];
          resourceValues.value = boot.resourceValues;
          sortPrivateResources(status.value.privateResources);
          console.log("Recieved static payload");
          break;

        case "responseRemoveMarketItem":
          if (msg.data.seller === username) {
            removeMyMarketItem(msg.data.seller, msg.data.marketItemID);
          } else {
            removeGlobalMarketItem(msg.data.seller, msg.data.marketItemID);
          }
          break;

        case "incomingCitizens":
          animatePlaneIncomming();
          break;

        case "outgoingCitizens":
          animatePlaneOutgoing();
          break;

        case "visitCityStatus":
          visitedCityStatus.value = msg.data as WorldStatus;
          console.log("Recieved visitCityStatus: ", visitedCityStatus.value);
          break;
      }
    } catch (err) {
      console.error("Fel vid JSON-parse eller struktur:", err);
    }
  };

  socket.onclose = () => { };
  socket.onerror = () => { };

  const music = new Audio(backgroundMusic);
  music.volume = 0.4;
  music.loop = true;
  music.play().catch(() => { });

  onUnmounted(() => {
    // Vill bara stänga när vi loggar ut, inte när vi går till andra sidor
    //socket?.close();
    music.pause();
  });
});

////// Animate plane //////
// Reactive refs for plane animation
const planeVisible = ref(false);
const planeTop = ref("0px");
const planeLeft = ref("0px");

// Animation function: plane flies from top-right to center
function animatePlaneIncomming() {
  // initial offscreen position
  planeVisible.value = true;
  planeTop.value = "-100px";
  planeLeft.value = window.innerWidth + "px";
  nextTick(() => {
    // trigger transition to center
    setTimeout(() => {
      planeTop.value = "50vh";
      planeLeft.value = "50vw";
    }, 50);
  });
  // hide after animation completes
  setTimeout(() => {
    planeVisible.value = false;
  }, 3000);
}

function animatePlaneOutgoing() {
  // Show it, positioned initially in the center
  planeVisible.value = true;
  planeTop.value = "50vh";
  planeLeft.value = "50vw";

  // Next tick, kick off the transition to bottom-left
  nextTick(() => {
    // small delay to let the initial styles apply
    setTimeout(() => {
      planeTop.value = "100vh"; // off the bottom
      planeLeft.value = "-150px"; // off the left
    }, 50);
  });

  // Hide after the animation finishes (4s)
  setTimeout(() => {
    planeVisible.value = false;
  }, 4000);
}

</script>


<template>
  <v-app>
    <div>
      <template v-if="!visitingOtherCityView">
        <v-card flat>
          <v-layout>
            <v-navigation-drawer app permanent width="165" color="#3FA14F" elevation="4" clipped class="sidebar">
              <!-- User Info -->
              <v-list dense nav class="pa-2">
                <v-list-item :prepend-avatar="profile" :title="username ?? 'Guest'" class="pl-0 text-subtitle-1" />
              </v-list>

              <v-divider />

              <!-- Main Menu Items -->
              <v-list dense nav class="pa-2 flex-grow-1">
                <v-list-subheader class="custom-list-subheader pl-0" style="font-size: 1rem; margin-left: 10px">
                  Market Place
                </v-list-subheader>
                <v-list-item style="margin-left: 20px" title="Store" @click="showStore = true" class="pl-0" />
                <v-list-item style="margin-left: 20px" title="Global Market" @click="showMarket = true" class="pl-0" />
                <v-list-item style="margin-left: 20px" title="Sell Resources" @click="showSellMarketItem = true"
                  class="pl-0" />
                <v-list-item style="margin-left: 20px" title="Sell To System" @click="showSellToSystem = true"
                  class="pl-0" />

                <v-divider class="my-2" />

                <v-list-subheader class="custom-list-subheader pl-0" style="font-size: 1rem; margin-left: 10px">
                  Buildings
                </v-list-subheader>
                <v-list-item style="margin-left: 20px" v-for="b in status?.ownedBuildings || []" :key="b.name"
                  :title="capitalize(b.name)" @click="openBuilding(b.name)" class="pl-0" />

                <v-list-subheader class="custom-list-subheader pl-0" style="font-size: 1rem; margin-left: 10px">
                  Leaderboard
                </v-list-subheader>
                <v-list-item style="margin-left: 20px" title="show leaderboard" @click="showLeaderboard = true"
                  class="pl-0" />
              </v-list>

              <template v-slot:append>
                <div class="pa-2 d-flex flex-column gap-2" style="color: white">
                  <v-btn block color="info" @click="showTutorial = true" style="font-size: 1rem; margin-bottom: 8px;">
                    Tutorial
                  </v-btn>
                  <v-btn block @click="logout" style="background-color: green; font-size: 1rem; pl-0">
                    Logout
                  </v-btn>
                </div>
              </template>
            </v-navigation-drawer>

            <GameWindow :owned-buildings="(status?.ownedBuildings || []).map((b) => b.name.toLowerCase())"
              :status="status" @building-clicked="handleGameBuildingClick" />
          </v-layout>
        </v-card>

        <GlobalEnvironment v-if="status" :global-resources="status.globalResources" />
        <LeaderboardOverlay v-model="showLeaderboard" :leaderboard="status?.leaderboard || []"
          @visitCity="visitOtherCity" />
        <SellToSystemOverlay v-model="showSellToSystem" :status="status" @sell-tosystem="sellToSystem"
          :resourceValues="resourceValues" />
        <MarketOverlay v-model="showMarket" :items="globalMarketItems" @buy-marketitem="buyMarketItem" />
        <SellMarketItemOverlay v-model="showSellMarketItem" :status="status" :offers="myMarketItems"
          @sell-marketitem="sellMarketItem" @remove-marketitem="removeMarketItem" />
        <StoreOverlay v-model="showStore" :status="status" :strap-by-name="strapByName" @buy-building="handleBuy" />
        <StatusOverlay v-if="status" :status="status" :city-resources="cityResources"
          :limited-resources="limitedResources" :climate-resources="climateResources" />
        <BuildingOverlay v-model="showBuilding" :building="selectedBuilding" :slider-values="buildingSliderValues"
          @update-slider="updateSliderValue" @set-citizens="handleCitizens" />
        <ChatOverlay ref="chatOverlayRef" v-model="showChat" :players="status?.leaderboard ?? []"
          :username="username ?? 'Guest'" @send-message="(receiver, msg) => sendChatMessage(username, receiver, msg)" />
        <TutorialOverlay v-model="showTutorial" />
        <HonorBar :honorLevel="honorLevel" />
      </template>

      <template v-else>
        <!--  för att visa en annan stad -->
        <OtherCityViewOverlay :visitedStatus="visitedCityStatus" @back="leaveVisitedCity" />
      </template>

      <teleport to="body">
        <div v-if="gotErrorMessage" :class="['error-message', errorMessageSuccess ? 'success' : 'error']">
          <p>{{ errorMessage }}</p>
        </div>
      </teleport>

      <img v-if="planeVisible" :src="plane" alt="plane animation" class="plane"
        :style="{ top: planeTop, left: planeLeft }" />
    </div>
  </v-app>
</template>

<style scoped>
.plane {
  position: fixed;
  width: 100px;
  height: auto;
  /* Double the transition time (was 2s) */
  transition: top 4s ease, left 4s ease;
  pointer-events: none;
  z-index: 9999;
}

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
