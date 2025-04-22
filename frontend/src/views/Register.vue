<template>
    <div class="login-container">
      <img src="@/assets/login_background.png" class="background-image" alt="Background" />
      <img src="@/assets/island.png" class="island-image" alt="Island" />
  
      <div class="login-content">
        <img src="@/assets/logo.png" alt="Carbon Quota Logo" class="logo" />
  
        <form @submit.prevent="register" class="login-form">
          <div class="input-group">
            <span class="input-icon">👤</span>
            <input v-model="username" placeholder="Username" class="form-input" />
          </div>
  
          <div class="input-group">
            <span class="input-icon">📧</span>
            <input v-model="email" placeholder="Email" type="email" class="form-input" />
          </div>
  
          <div class="input-group">
            <span class="input-icon">🔒</span>
            <input v-model="password" type="password" placeholder="Password" class="form-input" />
          </div>
  
          <div class="button-wrapper">
            <button type="submit" class="login-button">Register</button>
          </div>
  
          <div v-if="errorMessage" style="color: red; margin-top: 10px;">{{ errorMessage }}</div>
          <div v-if="successMessage" style="color: green; margin-top: 10px;">{{ successMessage }}</div>
  
          <div class="links">
            <a @click.prevent="goToLogin">Back to Login</a>
          </div>
        </form>
      </div>
    </div>
  </template>
  
  <script setup lang="ts">
  import { ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { getBackendIP } from '@/utils'
  
  const backendIP = getBackendIP()
  const username = ref('')
  const email = ref('')
  const password = ref('')
  const errorMessage = ref('')
  const successMessage = ref('')
  const router = useRouter()
  
  const register = async () => {
    errorMessage.value = ''
    successMessage.value = ''
    try {
      const response = await fetch(`http://${backendIP}/api/register`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({
          username: username.value,
          email: email.value,
          password: password.value
        })
      })
  
      if (!response.ok) {
        const errorText = await response.text()
        errorMessage.value = errorText || 'Registration failed'
        return
      }
  
      successMessage.value = 'Registration successful! You can now log in.'
      setTimeout(() => router.push('/login'), 1500)
    } catch (err) {
      errorMessage.value = 'Registration failed'
      console.error(err)
    }
  }
  
  const goToLogin = () => router.push('/login')
  </script>
  
  <style scoped>
  @import url('https://fonts.googleapis.com/css2?family=Fredoka:wght@400;600&display=swap');
  
  :global(body, html, #app) {
    margin: 0;
    padding: 0;
    width: 100%;
    height: 100%;
    overflow: hidden;
  }
  
  .login-container {
    width: 100vw;
    height: 100vh;
    font-family: 'Fredoka', sans-serif;
    display: flex;
    justify-content: center;
    align-items: center;
    overflow: hidden;
  }
  
  .background-image {
    position: absolute;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    object-fit: cover;
    z-index: 0;
  }
  
  .island-image {
    position: absolute;
    bottom: -180px;
    left: -350px;
    width: 750px;
    max-width: 90vw;
    z-index: 1;
    opacity: 1;
    pointer-events: none;
  }
  
  .login-content {
    z-index: 2;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  
  .logo {
    width: 220px;
    margin-bottom: 2rem;
  }
  
  .login-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    width: 100%;
    max-width: 360px;
  }
  
  .input-group {
    position: relative;
  }
  
  .input-icon {
    position: absolute;
    top: 50%;
    left: 15px;
    transform: translateY(-50%);
    font-size: 18px;
    color: #666;
  }
  
  .form-input {
    width: 100%;
    padding: 12px 12px 12px 40px;
    border-radius: 12px;
    border: 1px solid #ccc;
    font-size: 16px;
    background: #ffffffee;
    color: #2f855a;
  }
  
  .button-wrapper {
    display: flex;
    justify-content: center;
    margin-top: 1rem;
  }
  
  .login-button {
    background-color: #60A5FA;
    color: white;
    font-size: 16px;
    font-weight: bold;
    border: none;
    padding: 14px 30px;
    border-radius: 12px;
    cursor: pointer;
    transition: 0.3s ease;
  }
  
  .login-button:hover {
    background-color: #3B82F6;
  }
  
  .links {
    display: flex;
    justify-content: center;
    margin-top: 1rem;
    font-size: 14px;
    color: #c6f6d5;
  }
  
  .links a {
    color: #ffffff;
    text-shadow: 1px 1px 2px #00000055;
    text-decoration: none;
  }
  
  .links a:hover {
    text-decoration: underline;
  }
  </style>
  