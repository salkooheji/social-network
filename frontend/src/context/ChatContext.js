import React, {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { useAuth } from './AuthContext';
import useWebSocket from '../hooks/useWebSocket';

const ChatContext = createContext(null);

/** Normalize any incoming WS/REST shape and attach a stable threadKey. */
function normalizeMessage(raw, meId) {
  if (!raw) return null;

  // Support both {type,payload} and raw shapes
  const type = raw.type || (raw.payload?.groupId != null ? 'group' : 'private');
  const p = raw.payload || raw;

  const createdAt = p.createdAt || raw.createdAt || new Date().toISOString();

  // GROUP
  if (type === 'group' || p.groupId != null) {
    const groupId = p.groupId ?? raw.groupId ?? p.targetId;
    return {
      ...p,
      type: 'group',
      groupId,
      createdAt,
      threadKey: `group:${groupId}`,
    };
  }

  // PRIVATE
  const senderId   = p.senderId   ?? raw.senderId   ?? p.fromId;
  const receiverId = p.receiverId ?? raw.receiverId ?? p.toId ?? p.targetId;
  // Prefer server-provided peer/thread; else compute peer relative to me
  const peerId     = p.peerId ?? (senderId === meId ? receiverId : senderId);
  const threadKey  = p.threadKey ?? `private:${peerId}`;

  return {
    ...p,
    type: 'private',
    senderId,
    receiverId,
    createdAt,
    peerId,
    threadKey,
  };
}

export function ChatProvider({ children }) {
  const { user, loading: authLoading } = useAuth();
  const meId = user?.id;

  const [connected, setConnected] = useState(false);
  const [messagesByThread, setMessagesByThread] = useState({}); // { [threadKey]: Message[] }
  const { wsSingleton } = useWebSocket();
  const wsRef = useRef(null);

  // Flat array (legacy), not used by Chat.js below, but kept for compatibility.
  const messages = useMemo(
    () => Object.values(messagesByThread).flat(),
    [messagesByThread]
  );

  const pushToThread = (msg) => {
    if (!msg?.threadKey) return;
    setMessagesByThread((prev) => {
      const list = prev[msg.threadKey] || [];
      return { ...prev, [msg.threadKey]: [...list, msg] };
    });
  };

  /** Optional: clear a thread immediately (used on UI thread switch if desired). */
  const resetThread = (threadKey) => {
    if (!threadKey) return;
    setMessagesByThread((prev) => {
      if (!prev[threadKey]) return prev;
      return { ...prev, [threadKey]: [] };
    });
  };

  // Wire WebSocket -> CustomEvent("chatMessage") your hook emits
  useEffect(() => {
    if (authLoading || !user || !wsSingleton) return;

    wsRef.current = wsSingleton;
    setConnected(wsSingleton.readyState === WebSocket.OPEN);

    const onOpen  = () => setConnected(true);
    const onClose = () => setConnected(false);
    const onError = () => setConnected(false);

    const onChatEvent = (event) => {
      const data = event.detail; // {type,payload}
      const norm = normalizeMessage(data, meId);
      if (norm) pushToThread(norm);
    };

    wsSingleton.addEventListener?.('open', onOpen);
    wsSingleton.addEventListener?.('close', onClose);
    wsSingleton.addEventListener?.('error', onError);
    window.addEventListener('chatMessage', onChatEvent);

    return () => {
      window.removeEventListener('chatMessage', onChatEvent);
      wsSingleton.removeEventListener?.('open', onOpen);
      wsSingleton.removeEventListener?.('close', onClose);
      wsSingleton.removeEventListener?.('error', onError);
    };
  }, [authLoading, user, wsSingleton, meId]);

  // Send message (your API shape is unchanged)
  const sendMessage = (payload) => {
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(payload));
    }
  };

  // Load thread history once (private: /api/messages/private/:peerId, group: /api/groups/:gid/messages)
  const loadHistory = async ({ type, targetId }) => {
    if (!meId || !targetId) return;
    try {
      const url =
        type === 'group'
          ? `/api/groups/${targetId}/messages`
          : `/api/messages/private/${targetId}`;

      const res = await fetch(url, { credentials: 'include' });
      const list = await res.json(); // DB rows/DTOs

      const normalized = (list || [])
        .map((m) => normalizeMessage({ type, payload: m }, meId))
        .filter(Boolean);

      const tKey = type === 'group' ? `group:${targetId}` : `private:${targetId}`;
      setMessagesByThread((prev) => ({ ...prev, [tKey]: normalized }));
    } catch {
      // ignore; empty history is fine
    }
  };

  return (
    <ChatContext.Provider
      value={{
        connected,
        messages,           // legacy flat list (not used by Chat.js below)
        messagesByThread,   // the one we render from
        loadHistory,
        resetThread,
        sendMessage,
      }}
    >
      {children}
    </ChatContext.Provider>
  );
}

export function useChat() {
  const ctx = useContext(ChatContext);
  if (!ctx) throw new Error('useChat must be used within ChatProvider');
  return ctx;
}
