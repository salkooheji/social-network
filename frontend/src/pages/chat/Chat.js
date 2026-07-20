import React, { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FaPlus } from 'react-icons/fa';
import useWebSocket from '../../hooks/useWebSocket';
import MessageList from '../../components/chat/MessageList';
import MessageInput from '../../components/chat/MessageInput';
import UserSelectionModal from '../../components/chat/UserSelectionModal';
import './Chat.css';
import { getUser } from '../../api/users';
import { getCurrentUserId } from '../../api/auth';
import { getConversations, getPrivateMessages } from '../../api/messages';
import UserAvatar from '../../components/users/UserAvatar';
import NotFound from '../../pages/NotFound';
import { getOnlineUsers } from '../../api/users';

const normalizeMessage = (msg) => {
  if (!msg) return null;
  let createdAt = msg.createdAt;
  if (typeof createdAt === 'string') {
    try {
      if (!createdAt.includes('T')) {
        createdAt = createdAt.replace(' ', 'T') + 'Z';
      }
      createdAt = new Date(createdAt).toISOString();
    } catch {
      createdAt = new Date().toISOString();
    }
  } else if (createdAt instanceof Date) {
    createdAt = createdAt.toISOString();
  } else if (!createdAt) {
    createdAt = new Date().toISOString();
  }
  return { ...msg, createdAt };
};

const Chat = () => {
  const { userId } = useParams();
  const navigate = useNavigate();
  const receiverId = userId ? parseInt(userId, 10) : null;

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [currentUserId, setCurrentUserId] = useState(null);
  const [chatMessages, setChatMessages] = useState([]);
  const [receiver, setReceiver] = useState(null);
  const [conversations, setConversations] = useState([]);
  const [searchTerm, setSearchTerm] = useState('');
  const [showUserModal, setShowUserModal] = useState(false);
  const [isReceiverOnline, setIsReceiverOnline] = useState(false);
  const messagesEndRef = useRef(null);

  const { sendMessage: wsSendMessage } = useWebSocket();
  const onlineUsersRef = useRef(new Set()); // Use ref for online users

  // --- Track latest fetch to avoid out-of-order overwrites ---
  const lastFetchTokenRef = useRef(0);

  useEffect(() => {
    const fetchCurrentUserId = async () => {
      try {
        const id = await getCurrentUserId();
        setCurrentUserId(id);
      } catch (err) {
        setError('Authentication error — please login again');
        navigate('/login');
      }
    };
    fetchCurrentUserId();
  }, [navigate]);

  useEffect(() => {
    if (messagesEndRef.current) {
      messagesEndRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [chatMessages]);

  // Listen for online status updates
useEffect(() => {
  const handleOnlineStatusUpdate = (event) => {
    const { userId, isOnline, onlineUsers } = event.detail;
    
    // Update our ref with the latest online users
    if (onlineUsers) {
      onlineUsersRef.current = new Set(onlineUsers);
    }
    
    // Update receiver's online status if it's the current receiver
    if (receiverId && userId === receiverId) {
      setIsReceiverOnline(isOnline);
    }
    
    // Update conversations with online status and force a re-render
    setConversations(prevConversations => 
      prevConversations.map(conv => {
        const userIsOnline = onlineUsersRef.current.has(conv.userId || conv.id);
        return {
          ...conv,
          isOnline: userIsOnline
        };
      })
    );
  };
  
  window.addEventListener('onlineStatusUpdate', handleOnlineStatusUpdate);
  
  return () => {
    window.removeEventListener('onlineStatusUpdate', handleOnlineStatusUpdate);
  };
}, [receiverId]);

// Fetch initial online users on component mount
// Fetch initial online users on component mount
useEffect(() => {
  const fetchOnlineUsers = async () => {
    try {
      // use the axios helper that points to the backend
      const data = await getOnlineUsers(); // <-- comes from users.js

      // Accept a few shapes: { onlineUsers: [...] } or { online_users: [...] } or [...]
      let list = [];
      if (Array.isArray(data?.onlineUsers)) list = data.onlineUsers;
      else if (Array.isArray(data?.online_users)) list = data.online_users;
      else if (Array.isArray(data)) list = data;

      const ids = (list || [])
        .map((x) => Number(String(x).trim()))
        .filter((n) => Number.isFinite(n));

      onlineUsersRef.current = new Set(ids);

      // Update conversations with initial online status
      setConversations((prev) =>
        prev.map((conv) => ({
          ...conv,
          isOnline: onlineUsersRef.current.has(conv.userId || conv.id),
        }))
      );

      // Update receiver's online status
      if (receiverId) {
        setIsReceiverOnline(onlineUsersRef.current.has(receiverId));
      }
    } catch (err) {
      console.error('Failed to fetch online users:', err);
    }
  };

  if (currentUserId) {
    fetchOnlineUsers();
  }
}, [currentUserId, receiverId]);

  // --- WebSocket: only accept messages for the currently open thread ---
  useEffect(() => {
    if (!currentUserId) return;

    const handleWebSocketMessage = (event) => {
      const data = event.detail;
      if (!data || data.type !== 'private_message') return;

      const payload = normalizeMessage(data.payload);

      const isRelevant =
        receiverId &&
        ((payload.senderId === currentUserId && payload.receiverId === receiverId) ||
          (payload.senderId === receiverId && payload.receiverId === currentUserId));

      if (isRelevant) {
        setChatMessages((prev) => {
          const tempId = payload.tempId ? Number(payload.tempId) : null;
          const byId = (m) =>
            (m.id && payload.id && m.id === payload.id) ||
            (m.tempId && payload.tempId && Number(m.tempId) === tempId);

          const idx = prev.findIndex(byId);
          if (idx !== -1) {
            const next = [...prev];
            next[idx] = payload;
            next.sort((a, b) => new Date(a.createdAt) - new Date(b.createdAt));
            return next;
          }
          const next = [...prev, payload];
          next.sort((a, b) => new Date(a.createdAt) - new Date(b.createdAt));
          return next;
        });
      }

      // Sidebar updates (safe regardless of which chat is open)
      const otherId =
        payload.senderId === currentUserId ? payload.receiverId : payload.senderId;
      const lastTimeISO = payload.createdAt;

      setConversations((prev) => {
        const list = Array.isArray(prev) ? [...prev] : [];
        const idx = list.findIndex((c) => !c?.isGroup && (c.userId === otherId || c.id === otherId));

        if (idx !== -1) {
          const conv = { ...list[idx] };
          conv.lastMessage = payload.content;

          const cameFromOther = payload.senderId !== currentUserId;
          const viewingThisChat = receiverId === (conv.userId || conv.id);
          conv.unread = viewingThisChat ? 0 : (conv.unread || 0) + (cameFromOther ? 1 : 0);
          conv.lastTime = lastTimeISO;

          list.splice(idx, 1);
          return [conv, ...list];
        }

        const newConv = {
          id: otherId,
          userId: otherId,
          name: 'Loading...',
          avatar: '',
          lastMessage: payload.content,
          lastTime: lastTimeISO,
          unread: payload.senderId !== currentUserId && receiverId !== otherId ? 1 : 0,
          isGroup: false,
          isOnline: onlineUsersRef.current.has(otherId), // Use ref for online status
        };

        (async () => {
          try {
            const user = await getUser(otherId);
            setConversations((prevList) => {
              const i = prevList.findIndex((c) => c.userId === otherId || c.id === otherId);
              if (i === -1) return prevList;
              const updated = [...prevList];
              updated[i] = {
                ...updated[i],
                name: `${user.firstName} ${user.lastName}`,
                avatar: user.avatar || '',
              };
              return updated;
            });
          } catch (err) {
            console.error('Failed to fetch user info for new private chat:', err);
          }
        })();

        return [newConv, ...list];
      });
    };

    window.addEventListener('websocketMessage', handleWebSocketMessage);
    return () => window.removeEventListener('websocketMessage', handleWebSocketMessage);
  }, [currentUserId, receiverId]); // Remove getOnlineStatus from dependencies

  // --- Load sidebar conversations once ---
  useEffect(() => {
    if (!currentUserId) return;
    
    const fetchConversations = async () => {
      try {
        const data = await getConversations();
        
        // Handle null or undefined response
        if (!data) {
          setConversations([]);
          return;
        }
        
        // Ensure data is an array before mapping
        const conversationsData = Array.isArray(data) ? data : [];
        
        // Add online status to each conversation
        const conversationsWithOnlineStatus = conversationsData.map(conv => ({
          ...conv,
          isOnline: onlineUsersRef.current.has(conv.userId || conv.id) // Use ref for online status
        }));
        
        setConversations(conversationsWithOnlineStatus);
      } catch (err) {
        console.error('Error fetching conversations:', err);
        setConversations([]); // Set to empty array on error
      }
    };
    
    fetchConversations();
  }, [currentUserId]); // Remove getOnlineStatus from dependencies

  // --- Load the active thread. IMPORTANT: clear immediately on receiver change ---
  useEffect(() => {
    if (!currentUserId) return;

    // 1) Hard clear the previous thread immediately (prevents ghost)
    setChatMessages([]);
    setReceiver(null);

    if (!receiverId) {
      setLoading(false);
      return;
    }

    // 2) Token to ignore stale responses (prevents race overwrites)
    const token = Date.now();
    lastFetchTokenRef.current = token;

    const fetchChatInfo = async () => {
      try {
        setLoading(true);
        const [user, msgs] = await Promise.all([
          getUser(receiverId),
          getPrivateMessages(receiverId),
        ]);

        // Ignore if another navigation happened while we were fetching
        if (lastFetchTokenRef.current !== token) return;

        setReceiver(user);
        setChatMessages((msgs || []).map(normalizeMessage).filter(Boolean));
        
        // Set initial online status for receiver
        setIsReceiverOnline(onlineUsersRef.current.has(receiverId)); // Use ref for online status
      } catch (err) {
        if (lastFetchTokenRef.current !== token) return;
        console.error('Failed to load chat:', err);
        setChatMessages([]); // keep empty if failure
      } finally {
        if (lastFetchTokenRef.current === token) setLoading(false);
      }
    };

    fetchChatInfo();
  }, [receiverId, currentUserId]); // Remove getOnlineStatus from dependencies

  const handleSend = (content) => {
    if (!currentUserId || !content.trim() || !receiverId) return;

    const tempId = Date.now();
    const tempMessage = {
      tempId,
      senderId: currentUserId,
      receiverId,
      content,
      createdAt: new Date().toISOString(),
      isTemporary: true,
    };

    // Thread optimistic
    setChatMessages((prev) => [...prev, tempMessage]);

    // Sidebar optimistic
    setConversations((prev) => {
      const list = Array.isArray(prev) ? [...prev] : [];
      const idx = list.findIndex((c) => !c?.isGroup && (c.userId === receiverId || c.id === receiverId));
      const lastTimeISO = tempMessage.createdAt;

      if (idx !== -1) {
        const conv = { ...list[idx] };
        conv.lastMessage = content;
        conv.lastTime = lastTimeISO;
        conv.unread = 0;
        list.splice(idx, 1);
        return [conv, ...list];
      }

      const newConv = {
        id: receiverId,
        userId: receiverId,
        name: receiver ? `${receiver.firstName} ${receiver.lastName}` : 'New chat',
        avatar: receiver?.avatar || '',
        lastMessage: content,
        lastTime: lastTimeISO,
        unread: 0,
        isGroup: false,
        isOnline: isReceiverOnline, // Include online status
      };
      return [newConv, ...list];
    });

    // Send over WS
    wsSendMessage({
      type: 'private_message',
      receiverId,
      content,
      tempId,
    });
  };

  const handleSelectUser = (user) => {
    const existingConv = conversations.find(
      (conv) => conv.userId === user.id || (conv.id === user.id && !conv.isGroup)
    );
    if (existingConv) {
      navigate(`/chat/${user.id}`);
    } else {
      const newConv = {
        id: user.id,
        userId: user.id,
        name: `${user.firstName} ${user.lastName}`,
        avatar: user.avatar || '',
        lastMessage: 'Start a conversation',
        lastTime: new Date().toISOString(),
        unread: 0,
        isGroup: false,
        isOnline: onlineUsersRef.current.has(user.id), // Use ref for online status
      };
      setConversations((prev) => [newConv, ...prev]);
      navigate(`/chat/${user.id}`);
    }
  };

  const filteredConversations = conversations.filter((conv) =>
    conv?.name?.toLowerCase().includes(searchTerm.toLowerCase())
  );

  if (!currentUserId) return <div className="chat-loading">Loading user information...</div>;
  if (loading && receiverId) return <div className="chat-loading">Loading chat...</div>;

  return (
    <div className="chat-container">
      <div className="conversation-sidebar">
        <div className="sidebar-header">
          <h2>Chats</h2>
          {/* <div className="search-container">
            <input
              type="text"
              placeholder="   Search "
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
            />
            <button
              className="create-chat-button"
              onClick={() => setShowUserModal(true)}
              title="Start new chat"
            >
              <FaPlus />
            </button>
          </div> */}
        </div>

        <div className="conversation-list">
          {filteredConversations.map((conv) => (
            <div
              key={conv.id || conv.userId}
              className={`conversation-item ${(conv.id || conv.userId) === receiverId ? 'active' : ''}`}
              onClick={() => navigate(`/chat/${conv.id || conv.userId}`)}
            >
              <div className="conversation-avatar-container">
                <UserAvatar user={conv} size={50} />
                {conv.isOnline && <div className="online-indicator"></div>}
              </div>
              <div className="conversation-info">
                <div className="conversation-name">{conv.name || 'Unknown User'}</div>
                <div className="conversation-preview">{conv.lastMessage || 'No messages'}</div>
              </div>
              <div className="conversation-meta">
                <div className="conversation-time">
                  {conv.lastTime
                    ? new Date(conv.lastTime).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
                    : '--:--'}
                </div>
                {conv.unread > 0 && <div className="unread-count">{conv.unread}</div>}
              </div>
            </div>
          ))}
        </div>
      </div>

      <div className="main-chat-area">
        {receiverId ? (
          <>
            <div className="chat-header">
              <Link to="/chat" className="back-button" aria-label="Back to chats">
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <path d="M20 11H7.83L13.42 5.41L12 4L4 12L12 20L13.41 18.59L7.83 13H20V11Z" fill="#a88cff"/>
                </svg>
              </Link>

              {receiver ? (
                <>
                  <div className="receiver-avatar-container">
                    <UserAvatar user={receiver} size={48} />
                    {isReceiverOnline && <div className="online-indicator"></div>}
                  </div>
                  <div className="receiver-info">
                    <h2>{receiver.firstName} {receiver.lastName}</h2>
                    <div className={isReceiverOnline ? "online-status" : "offline-status"}>
                      {isReceiverOnline ? "Online" : "Offline"}
                    </div>
                  </div>
                </>
              ) : (
                <div className="receiver-info"><h2>Loading chat...</h2></div>
              )}
            </div>

            <div className="message-thread-container">
              {chatMessages.length > 0 ? (
                // Key by receiverId to force fresh mount of the list component
                <MessageList key={receiverId} messages={chatMessages} currentUserId={currentUserId} receiver={receiver} />
              ) : (
                <div className="thread-empty">No messages yet. Start a conversation!</div>
              )}
              <div ref={messagesEndRef} />
            </div>

            <div className="message-input-container">
              <MessageInput onSend={handleSend} />
            </div>
          </>
        ) : (
          <div className="no-conversation">
            <div className="placeholder-avatar" />
            <h3>Select a conversation to start chatting</h3>
            <p>Choose from your existing conversations or start a new one</p>
          </div>
        )}
      </div>

      <UserSelectionModal
        isOpen={showUserModal}
        onClose={() => setShowUserModal(false)}
        onSelectUser={handleSelectUser}
        currentUserId={currentUserId}
      />

      {error && (
        <div className="error-banner">
          {error}
          <button onClick={() => setError('')} className="close-error">×</button>
        </div>
      )}
    </div>
  );
};

export default Chat;