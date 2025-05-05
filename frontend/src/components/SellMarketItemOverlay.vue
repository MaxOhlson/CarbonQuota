< <template>
  <v-dialog v-model="dialog" width="600" transition="dialog-bottom-transition" @click:outside="close">
    <v-card class="pa-6" color="#3FA14F" dark>
      <v-toolbar flat color="transparent">
        <v-toolbar-title>Sell Resources</v-toolbar-title>
        <v-spacer />
        <v-btn icon @click="close">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-toolbar>

      <v-card-text>
        <!-- SELL FORM -->
        <v-form>
          <v-row dense>
            <v-col cols="12" sm="4">
              <v-select v-model="selectedResource" :items="resourceOptions" label="Resource" outlined dense />
            </v-col>

            <v-col cols="12" sm="4">
              <v-text-field v-model="quantity" label="Quantity" type="number" outlined dense />
            </v-col>

            <v-col cols="12" sm="4">
              <v-text-field v-model="price" label="Price" type="number" outlined dense />
            </v-col>

            <v-col cols="12">
              <v-btn color="red lighten-1" @click="sell" block>Sell</v-btn>
            </v-col>
          </v-row>
        </v-form>

        <!-- ACTIVE OFFERS -->
        <v-divider class="my-4" />
        <h3 class="mb-4 text-white font-weight-bold">Active offers</h3>

        <!-- Titlar för kolumner -->
        <v-row no-gutters class="w-100 px-4 pb-2 text-white font-weight-medium">
          <v-col cols="3">Resource</v-col>
          <v-col cols="3" class="text-center">Quantity</v-col>
          <v-col cols="3" class="text-right">Price</v-col>
        </v-row>

        <!-- Själva listan -->
        <v-list dense>
          <v-list-item v-for="(offer, index) in offers" :key="index" class="py-1">
            <v-row no-gutters class="w-100 px-4">
              <v-col cols="3">
                <strong>{{ offer.resource }}</strong>
              </v-col>
              <v-col cols="3" class="text-center">
                {{ offer.quantity }}
              </v-col>
              <v-col cols="3" class="text-right">
                {{ offer.cost }}
              </v-col>
              <v-col cols="2" style="margin-left: 35px">
                <v-btn color="red lighten-1" @click="remove(offer)" small>Remove</v-btn>
              </v-col>
            </v-row>
          </v-list-item>
        </v-list>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

  <script setup lang="ts">
  import { computed, ref, defineProps, defineEmits, watch } from "vue";
  import type { MarketItemInfo } from "@/types";

  const props = defineProps<{
    modelValue: boolean;
    status: {
      privateResources: Record<string, number>;
    } | null;
    offers: MarketItemInfo[];
  }>();

  const emits = defineEmits<{
    (e: "update:modelValue", value: boolean): void,
    (e: "sell-marketitem", resource: string, quantity: number, price: number): void,
    (e: "remove-marketitem", offer: MarketItemInfo): void;
  }>()

  const dialog = ref(props.modelValue);
  watch(() => props.modelValue, (val) => (dialog.value = val));
  watch(dialog, (val) => emits("update:modelValue", val));

  function close() {
    dialog.value = false;
  }

  // dummy form values (du sköter funktionalitet själv)
  const selectedResource = ref("");
  const quantity = ref(0);
  const price = ref(0);

  // här hämtar vi alla privata resurser och filtrerar bort "money", "pollution"
  const resourceOptions = computed(() => {
    if (!props.status) return [];
    return Object.keys(props.status.privateResources)
      .filter((key) => !["money", "pollution", "carbonfootprint"].includes(key.toLowerCase()))
      .map(formatName);
  });

  function formatName(name: string): string {
    return name.charAt(0).toUpperCase() + name.slice(1).toLowerCase();
  }

  const offers = computed(() => props.offers);


  function sell() {
    console.log("Selling:", selectedResource.value, quantity.value, price.value);
    emits("sell-marketitem", selectedResource.value, Number(quantity.value), Number(price.value));
  }

  function remove(offer: MarketItemInfo) {
    emits("remove-marketitem", offer);
  }
</script>

  <style scoped>
  .v-card {
    border-radius: 12px;
  }

  h3 {
    color: white;
  }
</style>
