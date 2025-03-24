<script setup lang="ts">
import { ref } from 'vue';
import Login from './Login.vue';
import { config } from '../config';

const isHosting = ref(false);
const isJoining = ref(false);
const hostIP = ref('');
const errorMessage = ref('');
const serverStatus = ref('');
const localIP = ref('');
const showCopySuccess = ref(false);
const statusMessage = ref('');

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text);
    showCopySuccess.value = true;
    setTimeout(() => {
      showCopySuccess.value = false;
    }, 2000);
  } catch (err) {
    errorMessage.value = 'Failed to copy IP address';
  }
};

const startHosting = async () => {
  try {
    isHosting.value = true;
    errorMessage.value = '';
    statusMessage.value = 'Starting server...';
    
    // First check if server is running
    try {
      const healthResponse = await fetch(`${config.apiUrl}/health`);
      if (!healthResponse.ok) {
        throw new Error('Server is not running. Please start the backend server first.');
      }
    } catch (error) {
      throw new Error('Server is not running. Please start the backend server by running: cd backend && go run main.go');
    }
    
    statusMessage.value = 'Getting your local IP address...';
    
    // Get local IP from backend
    const response = await fetch(`${config.apiUrl}/local-ip`);
    if (!response.ok) {
      const errorData = await response.json();
      throw new Error(errorData.error || 'Failed to get local IP address');
    }
    const data = await response.json();
    const detectedIP = data.ip;
    
    if (detectedIP) {
      localIP.value = detectedIP;
      serverStatus.value = 'running';
      statusMessage.value = 'Server is running!';
    } else {
      throw new Error('No local IP address found');
    }
  } catch (error) {
    console.error('Error starting server:', error);
    errorMessage.value = error.message || 'Failed to start server. Please make sure the backend is running.';
    statusMessage.value = 'Server failed to start';
    isHosting.value = false; // Reset hosting state on error
  }
};

const joinServer = async () => {
  if (!hostIP.value) {
    errorMessage.value = 'Please enter a valid IP address';
    return;
  }

  try {
    serverStatus.value = 'Connecting to server...';
    
    // Handle localhost specially
    const serverUrl = hostIP.value.toLowerCase() === 'localhost' 
      ? 'http://localhost:8080'
      : `http://${hostIP.value}:8080`;
    
    console.log('Attempting to connect to:', serverUrl);
    
    // Test the connection
    const response = await fetch(`${serverUrl}/health`, {
      method: 'GET',
      headers: {
        'Accept': 'application/json',
        'Content-Type': 'application/json'
      },
      mode: 'cors'
    });
    
    console.log('Response status:', response.status);
    
    if (response.ok) {
      // Update the API URL in localStorage
      localStorage.setItem('apiUrl', serverUrl);
      serverStatus.value = 'Connected successfully!';
      isJoining.value = true;
    } else {
      errorMessage.value = `Server returned status ${response.status}. Please check if the server is running.`;
    }
  } catch (error) {
    console.error('Connection error:', error);
    errorMessage.value = `Failed to connect to server: ${error.message}. Make sure the server is running and the IP address is correct.`;
  }
};
</script>

<template>
  <div class="min-h-screen bg-gray-100 flex items-center justify-center">
    <div v-if="!isHosting && !isJoining" class="max-w-md w-full space-y-8 p-8 bg-white rounded-lg shadow-md">
      <div class="text-center">
        <h2 class="text-3xl font-bold text-gray-900 mb-2">Welcome to CarbonQuests</h2>
        <p class="text-gray-600">Choose how you want to connect</p>
      </div>

      <div class="space-y-4">
        <div class="space-y-2">
          <button
            @click="startHosting"
            class="w-full py-3 px-4 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
          >
            Host a Server
          </button>
          <p class="text-sm text-gray-500 text-center">
            This will start a local server that others can connect to
          </p>
        </div>

        <div class="relative">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-gray-300"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-2 bg-white text-gray-500">Or</span>
          </div>
        </div>

        <div class="space-y-2">
          <input
            v-model="hostIP"
            type="text"
            placeholder="Enter host IP address"
            class="w-full px-4 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
          <button
            @click="joinServer"
            class="w-full py-3 px-4 bg-green-600 text-white rounded-md hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2"
          >
            Join Server
          </button>
          <p class="text-sm text-gray-500 text-center">
            Enter the IP address provided by the host
          </p>
        </div>
      </div>

      <p v-if="errorMessage" class="text-red-500 text-sm text-center">{{ errorMessage }}</p>
      <p v-if="serverStatus" class="text-blue-500 text-sm text-center">{{ serverStatus }}</p>
    </div>

    <div v-else-if="isHosting" class="max-w-md w-full space-y-8 p-8 bg-white rounded-lg shadow-md">
      <div class="text-center">
        <h2 class="text-3xl font-bold text-gray-900 mb-2">Server Running</h2>
        <p class="text-gray-600">Share this IP address with others who want to join:</p>
        
        <div class="mt-4 flex items-center justify-center space-x-2">
          <code class="px-4 py-2 bg-gray-100 rounded-md text-lg">{{ localIP }}</code>
          <button
            @click="copyToClipboard(localIP)"
            class="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
          >
            Copy
          </button>
        </div>
        
        <p v-if="showCopySuccess" class="text-green-500 text-sm mt-2">Copied to clipboard!</p>
        
        <button
          @click="isHosting = false"
          class="mt-6 text-sm text-blue-500 hover:underline"
        >
          Back to menu
        </button>
      </div>
    </div>

    <Login v-else />
  </div>
</template> 