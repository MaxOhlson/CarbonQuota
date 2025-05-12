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
const showPlayerList = ref(true);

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

  let chat = sender;
  if (receiver === "Global" || (receiver !== "Global" && sender == props.username)) {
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
      <img :src="chat" alt="chat-icon" class="chat-icon" />
      <div v-if="totalUnreadCount > 0" class="unread-badge">{{ totalUnreadCount }}</div>
    </div>


    <v-card v-else class="chat-card">
      <!-- Header -->
      <v-card-title class="chat-header">
        <span class="chat-title">Chat</span>
        <div class="chat-name">{{ selectedChat }}</div>
        <v-btn icon size="small" color="red" class="close-circle" @click="dialogVisible = false">
          <span style="color: white; font-size: 20px; font-weight: bold;">&#10005;</span>
        </v-btn>
      </v-card-title>

      <!-- Menu button -->
      <div class="menu-row">
        <v-btn class="menu-toggle" size="small" @click="showPlayerList = !showPlayerList">show/hide chats</v-btn>
      </div>

      <!-- Content -->
      <v-card-text>
        <v-row no-gutters>
          <!-- Player List -->
          <v-col cols="4" class="pr-2 player-list" v-show="showPlayerList">
            <v-list dense>
              <v-list-item @click="selectedChat = 'Global'" :class="{ 'active-chat': selectedChat === 'Global' }">
                <v-list-item-title>Global</v-list-item-title>
              </v-list-item>
              <v-list-item @click="selectedChat = 'Ai-buddy'" :class="{ 'active-chat': selectedChat === 'Ai-buddy' }">
                <v-list-item-title>Ai-buddy</v-list-item-title>
              </v-list-item>

              <!-- Divider for Online Players -->
              <div class="section-title">Online Players</div>

              <v-list-item v-for="user in props.players.filter(p => p.online && p.username !== props.username)"
                :key="user.username" @click="selectedChat = user.username"
                :class="{ 'active-chat': selectedChat === user.username }">
                <v-list-item-title>
                  {{ user.username }}
                  <span v-if="unreadCount[user.username]" class="unread-dot-small">{{ unreadCount[user.username]
                  }}</span>
                </v-list-item-title>
              </v-list-item>
            </v-list>
          </v-col>

          <!-- Chat Messages -->
          <v-col :cols="showPlayerList ? 8 : 12" class="pl-2">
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
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
  z-index: 9999;
}

.chat-button:hover {
  background-color: #2d7a3a;
}

.chat-card {
  width: 450px;
  max-height: 600px;
  display: flex;
  flex-direction: column;
  z-index: 9999;
  border-radius: 12px;
}

.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-right: 1rem;
}

.chat-title {
  font-weight: bold;
  font-size: 18px;
}

.chat-name {
  flex-grow: 1;
  text-align: center;
  font-size: 16px;
  color: #555;
  font-weight: 500;
}

.menu-row {
  display: flex;
  justify-content: flex-start;
  padding: 0.3rem 1rem;
  background-color: #f8f8f8;
  border-bottom: 1px solid #ddd;
}

.menu-toggle {
  background-color: #3fa14f !important;
  color: white !important;
  min-width: 30px;
  height: 30px;
  border-radius: 5%;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.15);
}

.chat-messages {
  height: 380px;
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
  object-fit: contain;
  display: block;
  position: relative;
  z-index: 1;
}

.close-circle {
  border-radius: 50% !important;
  width: 30px;
  height: 30px;
  min-width: 30px !important;
  color: white !important;
}

.player-list {
  background-color: #fafafa;
  border-radius: 0 0 0 12px;
  padding-top: 0.5rem;
}

.section-title {
  margin: 0.5rem 1rem 0.3rem;
  font-size: 0.85rem;
  font-weight: bold;
  color: #555;
  border-bottom: 1px solid #ddd;
  padding-bottom: 0.3rem;
}

.active-chat {
  background-color: #e0f2f1 !important;
  font-weight: bold;
}

.unread-dot-small {
  background-color: red;
  color: white;
  font-size: 12px;
  font-weight: bold;
  border-radius: 50%;
  padding: 0 6px;
  margin-left: 6px;
}

.unread-badge {
  position: absolute;
  top: -4px;
  right: -4px;
  width: 20px;
  height: 20px;
  background-color: red;
  color: white;
  font-size: 12px;
  font-weight: bold;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10000;
}
</style>
