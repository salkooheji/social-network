import React, { useState, useRef, useEffect } from 'react';
import './MessageInput.css';
import EmojiPicker from 'emoji-picker-react';

const MessageInput = ({ onSend, onCreateEvent }) => {
  const [message, setMessage] = useState('');
  const [showEmojiPicker, setShowEmojiPicker] = useState(false);
  const emojiPickerRef = useRef(null);
  
  // Handle clicking outside to close the emoji picker
  useEffect(() => {
    const handleClickOutside = (event) => {
      if (emojiPickerRef.current && 
          !emojiPickerRef.current.contains(event.target) &&
          !event.target.closest('.emoji-button')) {
        setShowEmojiPicker(false);
      }
    };

    document.addEventListener('mousedown', handleClickOutside);
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, []);

  const handleSubmit = (e) => {
    e.preventDefault();
    const content = message.trim();
    if (content) {
      onSend(content);
      setMessage(''); // Clear input after sending
      setShowEmojiPicker(false); // Close emoji picker
    }
  };

  const handleEmojiClick = (emojiObject) => {
    setMessage(prev => prev + emojiObject.emoji);
    // Keep picker open for multiple selections
  };

  const toggleEmojiPicker = () => {
    setShowEmojiPicker(prev => !prev);
  };

  return (
    <form className="message-input" onSubmit={handleSubmit}>
      {/* Emoji Picker Button */}
      <button 
        type="button" 
        className="emoji-button"
        onClick={toggleEmojiPicker}
        title="Add emoji"
      >
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path d="M12 2C6.47 2 2 6.47 2 12s4.47 10 10 10 10-4.47 10-10S17.53 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8zM8.5 11A1.5 1.5 0 1 0 8.5 8a1.5 1.5 0 0 0 0 3zm7 0A1.5 1.5 0 1 0 15.5 8a1.5 1.5 0 0 0 0 3zm-3.5 6.5c2.33 0 4.31-1.46 5.11-3.5H6.89c.8 2.04 2.78 3.5 5.11 3.5z" />
        </svg>
      </button>

      {/* Emoji Picker */}
      {showEmojiPicker && (
        <div className="emoji-picker-container" ref={emojiPickerRef}>
          <EmojiPicker 
            onEmojiClick={handleEmojiClick}
            skinTonesDisabled
            searchDisabled
            previewConfig={{ showPreview: false }}
            width="100%"
            height={350}
          />
        </div>
      )}

      {/* Message Input */}
      <input
        type="text"
        value={message}
        onChange={(e) => setMessage(e.target.value)}
        placeholder="Type a message..."
      />

      {/* Event Creation Button */}
      {onCreateEvent && (
        <button 
          type="button" 
          className="create-event-button" 
          onClick={onCreateEvent} 
          title="Create event"
        >
          +
        </button>
      )}

      {/* Send Button */}
      <button type="submit" disabled={!message.trim()} title="Send message">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z" />
        </svg>
      </button>
    </form>
  );
};

export default MessageInput;