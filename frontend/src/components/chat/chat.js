import React, { useEffect, useState } from 'react';
import { useChat } from '../context/ChatContext';
import MessageList from '../components/chat/MessageList';
import MessageInput from '../components/chat/MessageInput';
import './Chat.css';

export default function Chat() {
  const {
    messagesByThread,
    loadHistory,
    resetThread,
    sendMessage,
    connected,
  } = useChat();

  const [type, setType] = useState('private');   // 'private' | 'group'
  const [targetId, setTargetId] = useState('');  // string input

  const numericTargetId = Number(targetId) || 0;
  const threadKey = `${type}:${numericTargetId}`;

  // Hard-reset the view immediately on thread change, then load history if needed.
  useEffect(() => {
    if (!numericTargetId) return;
    resetThread(threadKey); // ensures no previous thread leaks visually
    if (!messagesByThread?.[threadKey]) {
      loadHistory({ type, targetId: numericTargetId });
    }
  }, [threadKey, numericTargetId, type, resetThread, loadHistory, messagesByThread]);

  const visibleMessages = messagesByThread?.[threadKey] || [];

  const handleSend = (content) => {
    if (!content || !numericTargetId) return;
    sendMessage({ type, targetId: numericTargetId, content });
  };

  return (
    <div className="chat-container">
      <h2>Chat {connected ? '🟢' : '🔴'}</h2>

      <div className="chat-controls">
        <select value={type} onChange={(e) => setType(e.target.value)}>
          <option value="private">Private</option>
          <option value="group">Group</option>
        </select>

        <input
          type="number"
          placeholder={type === 'private' ? 'User ID' : 'Group ID'}
          value={targetId}
          onChange={(e) => setTargetId(e.target.value)}
        />
      </div>

      {/* Key by thread to force a fresh mount per conversation */}
      <MessageList
        key={threadKey}
        messages={visibleMessages}
        currentTarget={{ type, id: numericTargetId }}
      />

      <MessageInput onSend={handleSend} />
    </div>
  );
}
