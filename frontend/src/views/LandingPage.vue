<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
//import { config } from '@/config'

const localIP = ref('')
const errorMessage = ref('')
const serverStatus = ref('')
const connectingToIP = ref('')
const isConnectedToServer = ref(false)

const startHosting = async () => {
  errorMessage.value = ''
  serverStatus.value = 'Starting server...'
  try {
    const response = await fetch('http://localhost:8080/local-ip')

    if (!response.ok) {
      throw new Error(`Server returned status ${response.status}`)
    }

    const contentType = response.headers.get('content-type') || ''
    if (!contentType.includes('application/json')) {
      const text = await response.text()
      throw new Error(`Unexpected response format: ${text}`)
    }

    const data = await response.json()

    if (!data.ip) {
      throw new Error('No IP address found in response')
    }
    
    localIP.value = data.ip
    serverStatus.value = `Server is running`
    console.log('Detected IP:', data.ip)

    // för att spara ip addressen och använda den vid kommunikation
    localStorage.setItem('apiUrl', `http://${data.ip}:8080`)
    isConnectedToServer.value = true

  } catch (error) {
    console.error('Error in startHosting:', error)
    errorMessage.value = (error as any).message || 'Unknown error'
    serverStatus.value = ''
  }
}

const joinServer = async () => {
  errorMessage.value = ''
  serverStatus.value = 'Connecting to server...'

  const ip = connectingToIP.value.trim()
  if (!ip) {
    errorMessage.value = 'Please enter a valid IP address'
    serverStatus.value = ''
    return
  }

  try {
    const response = await fetch(`http://${ip}:8080/health`)

    if (!response.ok) {
      throw new Error(`Server at ${ip} is not responding`)
    }

    const contentType = response.headers.get('content-type') || ''
    if (!contentType.includes('application/json')) {
      const text = await response.text()
      throw new Error(`Unexpected response from server: ${text}`)
    }

    const data = await response.json()
    if (data.status !== 'ok') {
      throw new Error('Server responded, but status is not ok')
    }

    serverStatus.value = `Connected to server at ${ip}`
    console.log('Successfully connected to server at', ip)
    
    // för att spara ip addressen och använda den vid kommunikation
    localStorage.setItem('apiUrl', `http://${ip}:8080`)
    isConnectedToServer.value = true
  } catch (error) {
    console.error('Error in joinServer:', error)
    errorMessage.value = (error as any).message || 'Failed to connect'
    serverStatus.value = ''
  }
}


</script>


<template>
  <div>
    <!-- Startmeny -->
    <div>
      <div>
        <h2>Welcome to CarbonQuests</h2>
        <p>Choose how you want to connect</p>
      </div>

      <div>
        <div>
          <button @click="startHosting">Host a Server</button>
          <p v-if="localIP" style="color: green;">Your local IP: {{ localIP }}</p>
          <p>This will start a local server that others can connect to</p>
        </div>

        <div>
          <div></div>
          <div>
            <span>Or enter the IP address provided by the host</span>
          </div>
        </div>

        <div>
          <input v-model="connectingToIP" type="text" placeholder="Enter host IP address" />
          <button @click="joinServer">Join Server</button>
        </div>
      </div>

      <p v-if="errorMessage" style="color: red;">{{ errorMessage }}</p>
      <p v-if="serverStatus" style="color: green;">{{ serverStatus }}</p>

      <router-link v-if="isConnectedToServer" to="/login">Go to Login</router-link>

    </div>

 

  </div>
  </template> 