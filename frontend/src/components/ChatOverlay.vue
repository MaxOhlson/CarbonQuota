<script setup lang="ts">
import chat from "@/assets/chat.png";
import { ref, computed, watch } from 'vue';
import type { LeaderboardUser, ChatMessage } from '@/types.ts';

const props = defineProps<{
  modelValue: boolean
  players: LeaderboardUser[]
  username: string
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'send-message', receiver: string, message: string): void
}>();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
});

const message = ref('');
const selectedChat = ref('Global');
watch(selectedChat, () => {
  if (!unreadCount.value[selectedChat.value]) {
    unreadCount.value[selectedChat.value] = 0;
  }
  unreadCount.value[selectedChat.value] = 0;
  setTimeout(scrollToBottom, 100);
});
const messages = ref<Record<string, Array<{
  sender: string;
  content: string;
  timestamp: string;
}>>>({});

const filteredMessages = computed(() => {
  return selectedChat.value && messages.value[selectedChat.value]
    ? messages.value[selectedChat.value]
    : [];
});

const chatList = computed(() => [
  'Global', 'Ai-buddy', ...props.players.filter(p => p.online && p.username !== props.username).map(p => p.username)
]);

const unreadCount = ref<Record<string, number>>({});
let totalUnreadCount = 0;
watch(unreadCount, (newCount) => {
  totalUnreadCount = Object.values(newCount).reduce((acc, count) => acc + count, 0);
}, { deep: true });

function scrollToBottom() {
  const chatContainer = document.querySelector('.chat-messages');
  if (chatContainer) {
    chatContainer.scrollTop = chatContainer.scrollHeight;
  }
}

watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    if (!unreadCount.value[selectedChat.value]) {
      unreadCount.value[selectedChat.value] = 0;
    }
    unreadCount.value[selectedChat.value] = 0;
    setTimeout(scrollToBottom, 100);

  }
});

function sendMessage() {
  if (message.value.trim()) {
    emit('send-message', selectedChat.value, message.value);
    message.value = '';
  }
}

function addMessage(chatMessage: ChatMessage) {
  const { sender, receiver, content } = chatMessage;

  // ta emot meddelande i den chat som man fick meddelande ifrån
  let chat = sender;
  // förutom om inte var ett globalt meddelande eller (om det är privat och det var man själv som skickade det=) 
  if (receiver === "Global" || receiver !== "Global" && sender == props.username) {
    // då vill man lägga till det i chatten som man har med den man vill skicka till
    chat = receiver;
  }

  if (!messages.value[chat]) {
    messages.value[chat] = [];
  }
  messages.value[chat].push({
    sender: sender,
    content: content,
    timestamp: new Date().toLocaleTimeString([], { hour12: false, hour: '2-digit', minute: '2-digit' })
  });

  if (!props.modelValue || selectedChat.value !== chat) {
    if (!unreadCount.value[chat]) {
      unreadCount.value[chat] = 0;
    }
    unreadCount.value[chat]++;
  } else {
    unreadCount.value[chat] = 0;
  }


  setTimeout(scrollToBottom, 0);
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
      <div v-if="totalUnreadCount > 0" class="unread-dot">{{ totalUnreadCount }}</div>
    </div>

    <v-card v-else class="chat-card">
      <v-card-title class="d-flex justify-space-between align-center">
        <span>Chat</span>
        <v-btn icon size="small" color="red" class="close-circle" @click="dialogVisible = false">
          <span style="color: white; font-size: 20px; font-weight: bold;">&#10005;</span>
        </v-btn>
      </v-card-title>

      <v-card-text>
        <v-row no-gutters>
          <!-- Player List -->
          <v-col cols="4" class="pr-2" style="border-right: 1px solid #ccc;">
            <v-list dense>
              <v-list-item v-for="user in chatList" :key="user" @click="selectedChat = user"
                :class="{ 'bg-grey-lighten-1': selectedChat === user }" class="cursor-pointer">
                <v-list-item-title>
                  {{ user }}
                  <span v-if="unreadCount[user]" class="unread-dot">{{ unreadCount[user] }}</span>
                </v-list-item-title>
              </v-list-item>
            </v-list>
          </v-col>

          <!-- Chat Window -->
          <v-col cols="8" class="pl-2">
            <div class="chat-messages">
              <div v-for="msg in filteredMessages" :key="msg.timestamp + msg.sender"
                :class="['message', msg.sender === 'System' ? 'system-message' : '', msg.sender === 'Global Event' ? 'global-event-message' : msg.sender === 'Local Event' ? 'local-event-message' : '']">
                <div class="message-header">
                  <strong>{{ msg.sender }}</strong>
                  <span class="message-time">{{ msg.timestamp }}</span>
                </div>
                <div class="message-content">{{ msg.content }}</div>
              </div>
            </div>

            <v-text-field v-model="message" label="Type a message" @keyup.enter="sendMessage" variant="outlined"
              density="comfortable" hide-details class="mt-4" />
          </v-col>
        </v-row>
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

.global-event-message {
  background-color: #ffebee;
  color: #b71c1c;
  font-style: italic;
  border-left: 4px solid #d32f2f;
}

.local-event-message {
  background-color: #fff3e0;
  /* Lighter orange */
  color: #e65100;
  font-style: italic;
  border-left: 4px solid #ff9800;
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

.close-circle {
  border-radius: 50% !important;
  width: 30px;
  height: 30px;
  min-width: 30px !important;
  color: white !important;
}
</style>
