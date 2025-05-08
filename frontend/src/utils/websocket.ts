export function websocketSendMessage(
  socket: WebSocket | null,
  messageType: string,
  data: object,
) {
  if (!socket) return;
  socket.send(
    JSON.stringify({
      messageType,
      data,
    }),
  );
}
