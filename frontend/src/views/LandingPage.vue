<template>
  <div>
    <!-- Cookie Clickable Button -->
    <div v-if="!cookieSet" class="cookie-button-container">
      <button class="subtle-splash-button" @click="startSplashScreen">
        Start game
      </button>
    </div>

    <!-- Splash screen with video and audio -->
<div v-if="cookieSet && !splashComplete" class="splash-screen">
  <video ref="splashVideoRef" class="splash-video" autoplay playsinline @ended="onSplashEnd">
    <source :src="splashVideo" type="video/mp4" />
    Your browser does not support the video tag.
  </video>

  <!-- Skip Intro Button -->
  <button class="skip-button" @click="skipIntro">Skip Intro</button>
</div>

    <!-- Landing Page Content -->
    <div v-else-if="splashComplete" class="landing-container">
      <div class="landing-box">
        <h2>Welcome to CarbonQuests</h2>
        <p>Choose how you want to connect</p>

        <div>
          <button @click="startHosting">Host a Server</button>
          <p v-if="localIP" style="color: green">
            Your local IP: {{ localIP }}
          </p>
          <p>This will start a local server that others can connect to</p>
        </div>

        <div style="margin-top: 2rem">
          <span>Or enter the IP address provided by the host</span>
          <input v-model="connectingToIP" type="text" placeholder="Enter host IP address" />
          <button @click="joinServer">Join Server</button>
        </div>

        <p v-if="errorMessage" style="color: red">{{ errorMessage }}</p>
        <p v-if="serverStatus" style="color: green">{{ serverStatus }}</p>

        <router-link v-if="isConnectedToServer" to="/login">Go to Login</router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { useRouter } from "vue-router";

// Import splash video and audio assets
import splashVideo from "@/assets/SplashVideo.mp4";

const router = useRouter();

const localIP = ref("");
const errorMessage = ref("");
const serverStatus = ref("");
const connectingToIP = ref("");
const isConnectedToServer = ref(false);

const splashComplete = ref(false);
const splashAudio = ref<HTMLAudioElement | null>(null); // Declare ref for the audio element
const cookieSet = ref(false); // Variable to track if cookie has been accepted

function onSplashEnd() {
  splashComplete.value = true;
  if (splashAudio.value) {
    splashAudio.value.pause(); // Stop the audio after video ends
  }
}
const splashVideoRef = ref<HTMLVideoElement | null>(null);

const skipIntro = () => {
  splashComplete.value = true;
  if (splashAudio.value) {
    splashAudio.value.pause();
  }
  if (splashVideoRef.value) {
    splashVideoRef.value.pause();
    splashVideoRef.value.currentTime = splashVideoRef.value.duration; // Jump to end
  }
};

onMounted(() => {
  // Access the audio element using ref
  splashAudio.value = document.querySelector("audio") as HTMLAudioElement;
  if (splashAudio.value) {
    splashAudio.value.volume = 0.7;
    splashAudio.value.play().catch((err) => {
      console.warn("Autoplay prevented:", err);
    });
  }
});

const startSplashScreen = () => {
  cookieSet.value = true; // Set the cookie as accepted
};

const startHosting = async () => {
  errorMessage.value = "";
  serverStatus.value = "Starting server...";
  try {
    const response = await fetch("http://localhost:8080/local-ip");

    if (!response.ok) {
      throw new Error(`Server returned status ${response.status}`);
    }

    const contentType = response.headers.get("content-type") || "";
    if (!contentType.includes("application/json")) {
      const text = await response.text();
      throw new Error(`Unexpected response format: ${text}`);
    }

    const data = await response.json();

    if (!data.ip) {
      throw new Error("No IP address found in response");
    }
    console.log(data.ip);
    localIP.value = data.ip;
    serverStatus.value = `Server is running`;
    localStorage.setItem("apiUrl", `127.0.0.1:8080`);
    isConnectedToServer.value = true;
  } catch (error) {
    errorMessage.value = (error as any).message || "Unknown error";
    serverStatus.value = "";
  }
};

const joinServer = async () => {
  errorMessage.value = "";
  serverStatus.value = "Connecting to server...";

  const ip = connectingToIP.value.trim();
  if (!ip) {
    errorMessage.value = "Please enter a valid IP address";
    serverStatus.value = "";
    return;
  }

  try {
    const response = await fetch(`http://${ip}:8080/health`);

    if (!response.ok) {
      throw new Error(`Server at ${ip} is not responding`);
    }

    const contentType = response.headers.get("content-type") || "";
    if (!contentType.includes("application/json")) {
      const text = await response.text();
      throw new Error(`Unexpected response from server: ${text}`);
    }

    const data = await response.json();
    if (data.status !== "ok") {
      throw new Error("Server responded, but status is not ok");
    }

    serverStatus.value = `Connected to server at ${ip}`;
    localStorage.setItem("apiUrl", `${ip}:8080`);
    isConnectedToServer.value = true;
  } catch (error) {
    errorMessage.value = (error as any).message || "Failed to connect";
    serverStatus.value = "";
  }
};
</script>

<style scoped>
:global(body, html, #app) {
  margin: 0;
  padding: 0;
  width: 100%;
  height: 100%;
  overflow: hidden;
  font-family: "Fredoka", sans-serif;
}

.splash-screen {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: black;
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
}

.splash-video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.cookie-button-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
}

.landing-container {
  position: relative;
  width: 100%;
  height: 100vh;
  overflow: hidden;
  display: flex;
  justify-content: center;
  align-items: center;
  background-image: url("@/assets/login_background.png");
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  text-align: center;
  color: white;
  padding: 2rem;
  box-sizing: border-box;
}

.landing-box {
  background-color: rgba(255, 255, 255, 0.95);
  padding: 2rem;
  border-radius: 24px;
  box-shadow: 0 12px 24px rgba(0, 0, 0, 0.1);
  max-width: 500px;
  width: 100%;
  color: #1f2937;
}

button {
  margin-top: 1rem;
  padding: 12px 20px;
  border: none;
  border-radius: 12px;
  background-color: #60a5fa;
  color: white;
  font-weight: bold;
  font-size: 16px;
  cursor: pointer;
  transition: background-color 0.3s;
}

button:hover {
  background-color: #3b82f6;
}

input {
  margin-top: 1rem;
  padding: 12px;
  border-radius: 12px;
  border: 1px solid #ccc;
  width: 100%;
  box-sizing: border-box;
}

a {
  display: inline-block;
  margin-top: 1.5rem;
  color: #1f2937;
  text-decoration: none;
  font-weight: bold;
}

a:hover {
  text-decoration: underline;
}

.cookie-button-container {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-image: url("@/assets/Background.jpg");
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 9999;
}

.subtle-splash-button {
  background-color: rgba(255, 255, 255, 0.05);
  /* translucent soft */
  color: #ccc;
  border: 1px solid rgba(255, 255, 255, 0.15);
  padding: 0.75em 1.5em;
  font-size: 1rem;
  border-radius: 0.75em;
  cursor: pointer;
  transition: all 0.2s ease-in-out;
  backdrop-filter: blur(4px);
}

.subtle-splash-button:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  border-color: rgba(255, 255, 255, 0.25);
}
.skip-button {
  position: absolute;
  top: 20px;
  right: 20px;
  background: rgba(0, 0, 0, 0.5);
  color: white;
  border: 1px solid white;
  padding: 0.5rem 1rem;
  border-radius: 8px;
  cursor: pointer;
  z-index: 10000;
  font-weight: bold;
  transition: background 0.2s;
}

.skip-button:hover {
  background: rgba(255, 255, 255, 0.2);
}

</style>
