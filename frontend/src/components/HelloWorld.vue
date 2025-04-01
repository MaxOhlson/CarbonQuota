<script setup lang="ts">
defineProps<{
  msg: string
}>()

import { ref } from 'vue'
import {getBackendIP} from '@/utils'

const backendIP = getBackendIP()

const name = ref('')
const message = ref('') 

const submitForm = async () => {
  const response = await fetch(`${backendIP}/api/name`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name: name.value })
  })

  const data = await response.json()
  console.log(data) 
  message.value = data.message
}


</script>

<template>
  <div class="greetings">
    <h1 class="green">{{ msg }}</h1>
    <h3>
      Welcome to CarbonQuest!
    </h3>
  </div>
  <!--prevent för att inte automatist ladda om sidan, eftersom det inte är nödvändigt???-->
  <form @submit.prevent="submitForm">
    <input v-model="name" placeholder="Skriv ditt namn" />
    <button type="submit">Skicka</button>
  </form>
  <p v-if="message">{{ message }}</p>
</template>


<style scoped>

</style>
