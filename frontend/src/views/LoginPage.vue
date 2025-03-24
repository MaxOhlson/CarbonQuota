<template>
    <h1>Welcome to CarbonQuest</h1>
    <form @submit.prevent="login">
      <input v-model="username" placeholder="Username" />
      <input v-model="password" placeholder="Password" />
      <button type="submit">Logga in</button>
    </form>
  
    <p v-if="errorMessage">{{ errorMessage }}</p>
  </template>
  
  <script setup lang="ts">
  import { ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { getBackendIP } from '@/utils'

  const backendIP = getBackendIP()
  
  const username = ref('')
  const password = ref('')
  const errorMessage = ref('')
  const router = useRouter()
  
  const login = async () => {
    try {
      const response = await fetch(`${backendIP}/api/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          username: username.value,
          password: password.value
        })
      })
  
      if (!response.ok) {
        const errorText = await response.text()
        errorMessage.value = errorText || 'Fel användarnamn eller lösenord'
        return
      }
  
      const data = await response.json()
      localStorage.setItem("token", data.token)
      router.push('/homepage')
    } catch (err) {
      errorMessage.value = 'Något gick fel med inloggningen'
      console.error(err)
    }
  }
  </script>
  
  