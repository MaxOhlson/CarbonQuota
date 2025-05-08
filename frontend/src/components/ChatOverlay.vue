<script setup lang="ts">
import chat from "@/assets/chat.png";
import { ref, computed, watch } from 'vue';

const props = defineProps<{
  modelValue: boolean
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'send-message', message: string): void
}>();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
});

const message = ref('');
const messages = ref<Array<{
  chatType: string;
  sender: string;
  content: string;
  timestamp: string;
}>>([]);

const unreadCount = ref(0);

function scrollToBottom() {
  const chatContainer = document.querySelector('.chat-messages');
  if (chatContainer) {
    chatContainer.scrollTop = chatContainer.scrollHeight;
  }
}

watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    setTimeout(scrollToBottom, 100);
    unreadCount.value = 0;
  }
});

function sendMessage() {
  if (message.value.trim()) {
    emit('send-message', message.value);
    message.value = '';
  }
}

function addMessage(sender: string, content: string, chatType: string) {
  messages.value.push({
    sender,
    content,
    chatType,
    timestamp: new Date().toLocaleTimeString()
  });

  if (!dialogVisible.value) {
    unreadCount.value++;
  }

  setTimeout(() => {
    const chatContainer = document.querySelector('.chat-messages');
    if (chatContainer) {
      chatContainer.scrollTop = chatContainer.scrollHeight;
    }
  }, 0);
}

defineExpose({
  addMessage
});
</script>

<template>
  <div class="chat-container">
    <div v-if="!dialogVisible" class="chat-button" @click="dialogVisible = true">
      <v-icon>mdi-chat</v-icon>
      <img :src="chat" alt="chat-icon" class="chat-icon" />
      <div v-if="unreadCount > 0" class="unread-dot">{{ unreadCount }}</div>
    </div>

    <v-card v-else class="chat-card">
      <v-card-title class="d-flex justify-space-between align-center">
        <span>Chat</span>
        <v-btn variant="text" @click="dialogVisible = false">
          Close
        </v-btn>
      </v-card-title>

      <v-card-text>
        <div class="chat-messages">
          <div v-for="msg in messages" :key="msg.timestamp + msg.sender"
            :class="['message', msg.chatType === 'system' ? 'system-message' : '', msg.chatType === 'event' ? 'event-message' : '']">
            <div class="message-header">
              <strong>{{ msg.sender }}</strong>
              <span class="message-time">{{ msg.timestamp }}</span>
            </div>
            <div class="message-content">{{ msg.content }}</div>
          </div>
        </div>

        <v-text-field v-model="message" label="Type a message" @keyup.enter="sendMessage" variant="outlined"
          density="comfortable" hide-details class="mt-4"></v-text-field>
      </v-card-text>
    </v-card>
  </div>
</template>

<style scoped>
.chat-container {
  position: fixed;
  bottom: 20px;
  right: 20px;
  z-index: 9999;
}

.chat-button {
  width: 50px;
  height: 50px;
  background-color: #3fa14f;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
  color: white;
  z-index: 9999;
  position: relative;
}

.chat-button:hover {
  background-color: #2d7a3a;
}

.unread-dot {
  position: absolute;
  top: 0;
  right: 0;
  width: 20px;
  height: 20px;
  background-color: red;
  color: white;
  font-size: 14px;
  font-weight: bold;
  border-radius: 50%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.chat-card {
  width: 350px;
  max-height: 500px;
  display: flex;
  flex-direction: column;
  z-index: 9999;
}

.chat-messages {
  height: 300px;
  overflow-y: auto;
  margin-bottom: 1rem;
  padding: 1rem;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.message {
  margin-bottom: 0.5rem;
  padding: 0.5rem;
  background-color: white;
  border-radius: 4px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
}

.system-message {
  background-color: #e3f2fd;
  color: #0d47a1;
  font-style: italic;
  border-left: 4px solid #2196f3;
}

.event-message {
  background-color: #fff8e1;
  color: #ff6f00;
  font-style: italic;
  border-left: 4px solid #ffb300;
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.25rem;
}

.message-time {
  font-size: 0.75rem;
  color: #666;
}

.message-content {
  word-break: break-word;
}

.chat-icon {
  width: 35px;
  height: 35px;
  margin-right: 22px;
}
</style>
