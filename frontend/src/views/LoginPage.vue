<template>
  <h1>Welcome to CarbonQuest</h1>

  <div v-if="register">
    <form @submit.prevent="registerUser">
      <input v-model="username" placeholder="Username" />
      <input v-model="password" placeholder="Password" />
      <button type="submit">Registrera</button>
    </form>
  </div>

  <div v-else>
    <form @submit.prevent="login">
      <input v-model="username" placeholder="Username" />
      <input v-model="password" placeholder="Password" />
      <button type="submit">Logga in</button>
    </form>
  </div>

  <!-- Växlingsknappen -->
  <button @click="register = !register" style="margin-top: 1rem;">
    {{ register ? 'Redan medlem? Logga in här' : 'Ny användare? Registrera dig' }}
  </button>

  <p v-if="errorMessage">{{ errorMessage }}</p>
</template>

  
  <script setup lang="ts">
  import { ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { getBackendIP } from '@/utils'

  const backendIP = getBackendIP()

  const register = ref(false)
  const username = ref('')
  const password = ref('')
  const errorMessage = ref('')
  const router = useRouter()

  const registerUser = async () => {
    try {
      const response = await fetch(`${backendIP}/api/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          username: username.value,
          password: password.value
        })
      })
      
      if (!response.ok) {
        const errorText = await response.text()
        errorMessage.value = errorText || 'Användare finns redan'
        return
      }
  
      const data = await response.json() // detta ger error
      localStorage.setItem("token", data.token)
      router.push('/homepage')
    } catch (err) {
      errorMessage.value = 'Något gick fel med registreringen'
      console.error(err)
    }
  }
  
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
  
  