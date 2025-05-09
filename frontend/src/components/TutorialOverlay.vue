<template>
  <v-dialog v-model="dialog" persistent max-width="700" transition="dialog-bottom-transition" @click:outside="close">
    <v-card elevation="4">
      <v-toolbar color="#3FA14F" dark flat>
        <v-toolbar-title>Tutorial</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close"><v-icon>mdi-close</v-icon></v-btn>
      </v-toolbar>
      <v-container class="tutorial-content" fluid>
        <v-row>
          <v-col cols="12">
            <h2 class="mb-2">How to Play</h2>
            <div class="tutorial-frame">
              <p v-if="currentFrame === 0">
                <strong>Store:</strong> Buy new buildings to expand your city. Click Store in the sidebar to see available buildings. Each building has a description, cost, and resource effects.
              </p>
              <p v-else-if="currentFrame === 1">
                <strong>Your Resources:</strong> On the right, you can see your city, limited, and climate resources. The global environment is shown in the top left.
              </p>
              <p v-else-if="currentFrame === 2">
                <strong>Assign Citizens:</strong> Click on a building you own to assign citizens and manage production.
              </p>
              <p v-else-if="currentFrame === 3">
                <strong>Market:</strong> Buy resources from other players in the Global Market. Sell to others via Sell Resources or to the system via Sell to System.
                Trading with higher-honor players boosts your honor, trading with lower-honor players lowers it.
              </p>
              <p v-else-if="currentFrame === 4">
                <strong>Leaderboard:</strong> See how you rank against other players based on your city's honor and progress.
              </p>
              <p v-else-if="currentFrame === 5">
                <strong>Chat:</strong> Open the chat in the bottom right to talk with other players and get information about global events.
              </p>
            </div>
            <v-alert type="info" border="start" colored-border class="mb-4">
              <span v-if="currentFrame === 0">Tip: Check the store to see what buildings you can buy and their effects.</span>
              <span v-else-if="currentFrame === 1">Tip: Hover over resource icons to see more detailed information.</span>
              <span v-else-if="currentFrame === 2">Tip: Balance your citizens between your buildings to maximize production.</span>
              <span v-else-if="currentFrame === 3">Tip: Set a limit on the minimal honor required to buy your offer when selling resources.</span>
              <span v-else-if="currentFrame === 4">Tip: Develop your city and keep your honor high to increase your score.</span>
              <span v-else-if="currentFrame === 5">Tip: Use the chat to collaborate with other players.</span>
            </v-alert>
            <div class="d-flex justify-space-between">
              <v-btn color="secondary" @click="prevFrame" :disabled="currentFrame === 0">Previous</v-btn>
              <v-btn color="primary" @click="nextFrame">{{ currentFrame === 5 ? 'Got it!' : 'Next' }}</v-btn>
            </div>
          </v-col>
        </v-row>
      </v-container>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch, defineProps, defineEmits } from "vue";
const props = defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ (e: "update:modelValue", value: boolean): void }>();
const dialog = ref(props.modelValue);
watch(() => props.modelValue, (v) => {
  dialog.value = v;
  if (v) {
    currentFrame.value = 0;
  }
});
watch(dialog, (v) => emit("update:modelValue", v));
const close = () => { dialog.value = false; };

const currentFrame = ref(0);
const nextFrame = () => {
  if (currentFrame.value < 5) {
    currentFrame.value++;
  } else {
    close();
  }
};
const prevFrame = () => {
  if (currentFrame.value > 0) {
    currentFrame.value--;
  }
};
</script>

<style scoped>
.tutorial-content {
  font-size: 1.1rem;
}
.tutorial-frame {
  margin-bottom: 20px;
}
</style> 