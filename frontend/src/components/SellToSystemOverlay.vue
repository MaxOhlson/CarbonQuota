< <template>
  <v-dialog v-model="dialog" width="600" transition="dialog-bottom-transition" @click:outside="close">
    <v-card class="pa-6" color="#3FA14F" dark>
      <v-toolbar flat color="transparent">
        <v-toolbar-title>Sell To System</v-toolbar-title>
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

            <v-col cols="12">
              <v-btn color="red lighten-1" @click="sell" block>Sell</v-btn>
            </v-col>
          </v-row>
        </v-form>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

  <script setup lang="ts">
  import { computed, ref, defineProps, defineEmits, watch } from "vue";

  const props = defineProps<{
    modelValue: boolean;
    status: {
      privateResources: Record<string, number>;
    } | null;
  }>();

  const emits = defineEmits<{
    (e: "update:modelValue", value: boolean): void,
    (e: "sell-marketitem", resource: string, quantity: number, price: number): void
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
      .filter((key) => !["money", "pollution", "carbonfootprint", "citizens"].includes(key.toLowerCase()))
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
</script>

  <style scoped>
  .v-card {
    border-radius: 12px;
  }

  h3 {
    color: white;
  }
</style>
