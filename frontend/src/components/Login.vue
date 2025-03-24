<script setup lang="ts">
import { ref } from 'vue';
import { config } from '../config';

const email = ref('');
const password = ref('');
const errorMessage = ref('');
const successMessage = ref('');
const isRegistering = ref(false);
const isLoading = ref(false);
const statusMessage = ref('');

const submit = async () => {
  errorMessage.value = '';
  successMessage.value = '';
  statusMessage.value = '';
  isLoading.value = true;

  if (!email.value || !password.value) {
    errorMessage.value = 'Email and password are required';
    isLoading.value = false;
    return;
  }

  try {
    statusMessage.value = isRegistering.value ? 'Creating your account...' : 'Logging in...';
    const endpoint = isRegistering.value ? `${config.apiUrl}/register` : `${config.apiUrl}/login`;
    
    const response = await fetch(endpoint, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        'Accept': 'application/json'
      },
      body: JSON.stringify({ email: email.value, password: password.value }),
    });

    const data = await response.json();

    if (response.ok) {
      successMessage.value = data.message;
      statusMessage.value = isRegistering.value ? 'Account created successfully!' : 'Logged in successfully!';
      // You might want to redirect or update the UI state here
    } else {
      errorMessage.value = data.error || 'An error occurred';
      statusMessage.value = 'Operation failed';
    }
  } catch (error) {
    errorMessage.value = 'Failed to connect to server. Please check your connection.';
    statusMessage.value = 'Connection error';
  } finally {
    isLoading.value = false;
  }
};
</script>

<template>
  <div class="flex items-center justify-center min-h-screen bg-gray-100">
    <div class="w-full max-w-sm p-6 bg-white rounded-lg shadow-md">
      <h2 class="text-2xl font-bold text-center mb-4">{{ isRegistering ? 'Register' : 'Login' }}</h2>
      <form @submit.prevent="submit">
        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700">Email</label>
          <input 
            v-model="email" 
            type="email" 
            class="w-full p-2 mt-1 border rounded-md" 
            placeholder="Enter email"
            :disabled="isLoading"
          />
        </div>
        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700">Password</label>
          <input 
            v-model="password" 
            type="password" 
            class="w-full p-2 mt-1 border rounded-md" 
            placeholder="Enter password"
            :disabled="isLoading"
          />
        </div>
        
        <div class="space-y-2 mb-4">
          <p v-if="errorMessage" class="text-red-500 text-sm">{{ errorMessage }}</p>
          <p v-if="successMessage" class="text-green-500 text-sm">{{ successMessage }}</p>
          <p v-if="statusMessage" class="text-blue-500 text-sm">{{ statusMessage }}</p>
        </div>

        <button 
          type="submit" 
          class="w-full p-2 text-white bg-blue-500 rounded-md hover:bg-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="isLoading"
        >
          <span v-if="isLoading" class="inline-block animate-spin mr-2">⌛</span>
          {{ isLoading ? 'Processing...' : (isRegistering ? 'Register' : 'Login') }}
        </button>
      </form>
      
      <button 
        @click="isRegistering = !isRegistering" 
        class="mt-4 text-sm text-blue-500 hover:underline"
        :disabled="isLoading"
      >
        {{ isRegistering ? 'Already have an account? Login' : 'Don\'t have an account? Register' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
</style>
