import { useEffect, useState } from 'react';
import { useAuth } from '../context/AuthContext';

let wsSingleton = null;
let reconnecting = false;
let onlineUsers = new Set(); // Track online users globally
let seenFollowRequests = new Set();

const useWebSocket = () => {
  const { isAuthenticated, loading, user } = useAuth();
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    // Wait until auth is done and user is logged in
    if (loading || !isAuthenticated) return;

    // Already connected
    if (wsSingleton) return;

    const connect = () => {
      wsSingleton = new WebSocket(`ws://localhost:8080/ws`);

      wsSingleton.onopen = () => {
        console.log("✅ WebSocket connected");
        reconnecting = false;
        setIsConnected(true);

        // Dispatch connected event
        window.dispatchEvent(new CustomEvent("websocketConnected"));
      };

      wsSingleton.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          console.log("WS message: ", data);

          if (data.type === "notification" && data.payload) {
            // Dispatch the inner notification object, not the envelope
            window.dispatchEvent(new CustomEvent("notification", { detail: data.payload }));
          }

          if (data.type === 'user_online' || data.type === 'user_offline') {
            window.dispatchEvent(new CustomEvent("onlineStatusUpdate", {
              detail: data
            }));
          }

          if (data.type === 'group_join_request' && data.payload) {
            const { groupId, user, requestId, message } = data.payload;

            const notification = {
              id: requestId || Date.now(),
              type: 'group_join_request',
              is_read: false, // keep backend shape
              created_at: new Date().toISOString(),
              payload: { groupId, requestId, user, message }
            };

            window.dispatchEvent(new CustomEvent("notification", { detail: notification }));
          }

          if (data.type === 'message' && data.payload) {
            window.dispatchEvent(new CustomEvent("chatMessage", { detail: data.payload }));
          }

          if (data.type === 'group_created' && data.payload) {
            const group = data.payload;
            window.dispatchEvent(new CustomEvent('newGroup', { detail: group }));
            window.dispatchEvent(new CustomEvent('navigateToGroup', { detail: group.id }));
          }

          // Handle online/offline status updates
          if (data.type === 'user_online' && data.userId) {
            onlineUsers.add(data.userId);
            window.dispatchEvent(new CustomEvent('onlineStatusUpdate', {
              detail: { userId: data.userId, isOnline: true, onlineUsers: Array.from(onlineUsers) }
            }));
          }

          if (data.type === 'user_offline' && data.userId) {
            onlineUsers.delete(data.userId);
            window.dispatchEvent(new CustomEvent('onlineStatusUpdate', {
              detail: { userId: data.userId, isOnline: false, onlineUsers: Array.from(onlineUsers) }
            }));
          }

          // Handle initial online users list
          if (data.type === 'user_online' && data.onlineUsers) {
            onlineUsers = new Set(data.onlineUsers);
            window.dispatchEvent(new CustomEvent('onlineStatusUpdate', {
              detail: { onlineUsers: Array.from(onlineUsers) }
            }));
          }

          // 🔔 LIVE event response updates (user-agnostic payload from server)
          // Server should broadcast: { type: "event_response_updated", payload: EventWithResponses }
          if (data.type === 'event_response_updated' && data.payload) {
            const ev = data.payload; // { id, groupId, title, responses: [{userId, response, ...}], ... }
            const me = user?.id;
            const myStatus = ev.responses?.find(r => r.userId === me)?.response || "";

            // Dispatch with per-user status computed on the client
            window.dispatchEvent(new CustomEvent('eventResponsesUpdated', {
              detail: { ...ev, userStatus: myStatus }
            }));
          }

          window.dispatchEvent(new CustomEvent('websocketMessage', { detail: data }));

        } catch (err) {
          console.error("❌ Error parsing WS message:", err);
        }
      };

      wsSingleton.onclose = () => {
        console.log("⚠️ WebSocket disconnected");
        setIsConnected(false);
        if (!reconnecting) {
          reconnecting = true;
          setTimeout(() => {
            wsSingleton = null;
            connect();
          }, 3000);
        }
      };

      wsSingleton.onerror = (err) => {
        console.error("WS error:", err);
        setIsConnected(false);
      };
    };

    connect();

    // Shared app-wide socket — a single component unmounting must NOT
    // close it, or navigating between pages kills live updates.
    return () => {};
  }, [loading, isAuthenticated, user?.id]); // include user.id so myStatus recomputes if user changes

  const sendMessage = (message) => {
    if (wsSingleton && wsSingleton.readyState === WebSocket.OPEN) {
      wsSingleton.send(JSON.stringify(message));
    } else {
      console.error('⚠️ WebSocket not open. Message not sent:', message);
    }
  };

  // Add a method to get current online status
  const getOnlineStatus = (userId) => {
    return onlineUsers.has(userId);
  };

  // Add a method to get all online users
  const getOnlineUsers = () => {
    return Array.from(onlineUsers);
  };

  return {
    sendMessage,
    wsSingleton,
    isConnected,
    getOnlineStatus,
    getOnlineUsers
  };
};

export default useWebSocket;
