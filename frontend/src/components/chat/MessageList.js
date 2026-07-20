import React, { useState, useEffect, useCallback } from 'react';
import './MessageList.css';
import UserAvatar from '../users/UserAvatar';
import { respondToGroupEvent } from '../../api/groups';

const MessageList = ({
  messages,
  currentUserId,
  receiver,
  isGroupChat,
  groupMembers,
  groupId,
  onEventResponse // ✅ New prop from GroupChat
}) => {
  // { [eventId]: { attendees: [{ userId, response }], userStatus? } }
  const [responses, setResponses] = useState({});

  // ✅ Initialize from HTTP-fetched messages with better data handling
  useEffect(() => {
    const initial = {};
    (messages || []).forEach(m => {
      if (m.event) {
        const event = m.event;
        
        // Handle different response formats
        let attendees = [];
        
        if (Array.isArray(event.responses)) {
          // Old format: array of response objects
          attendees = event.responses.map(r => ({
            userId: r.userId || r.userID,
            response: r.response,
            firstName: r.firstName || '',
            lastName: r.lastName || '',
            avatar: r.avatar || ''
          }));
        } else if (event.responses && typeof event.responses === 'object') {
          // New format: { going: [...], not_going: [...] }
          const goingUsers = (event.responses.going || []).map(u => ({
            userId: u.id,
            response: 'going',
            firstName: u.firstName || '',
            lastName: u.lastName || '',
            avatar: u.avatar || ''
          }));
          
          const notGoingUsers = (event.responses.not_going || []).map(u => ({
            userId: u.id,
            response: 'not_going',
            firstName: u.firstName || '',
            lastName: u.lastName || '',
            avatar: u.avatar || ''
          }));
          
          attendees = [...goingUsers, ...notGoingUsers];
        }

        initial[event.id] = {
          attendees,
          userStatus: event.userStatus || undefined
        };
      }
    });
    
    console.log('🎯 Initialized event responses:', initial);
    setResponses(initial);
  }, [messages]);

  // ✅ Listen for live WebSocket responses
  const handleWs = useCallback(evt => {
    const data = evt.detail;
    
    if (data.type === 'event_response' && data.payload) {
      const eventPayload = data.payload;
      console.log('📡 Received event response update:', eventPayload);
      
      // Update the responses state with new data
      setResponses(prev => {
        let attendees = [];
        
        // Handle structured response format
        if (eventPayload.responses && typeof eventPayload.responses === 'object') {
          const goingUsers = (eventPayload.responses.going || []).map(u => ({
            userId: u.id,
            response: 'going',
            firstName: u.firstName || '',
            lastName: u.lastName || '',
            avatar: u.avatar || ''
          }));
          
          const notGoingUsers = (eventPayload.responses.not_going || []).map(u => ({
            userId: u.id,
            response: 'not_going', 
            firstName: u.firstName || '',
            lastName: u.lastName || '',
            avatar: u.avatar || ''
          }));
          
          attendees = [...goingUsers, ...notGoingUsers];
        }

        const myStatus = attendees.find(a => a.userId === currentUserId)?.response;
        const updated = {
         ...prev,
         [eventPayload.id]: {
           attendees,
           userStatus: myStatus
         }
        };
        
        console.log('🔄 Updated responses state:', updated);
        return updated;
      });
    }
  }, [currentUserId]);

  useEffect(() => {
    window.addEventListener('websocketMessage', handleWs);
    return () => window.removeEventListener('websocketMessage', handleWs);
  }, [handleWs]);

  // ✅ Enhanced response handler with both HTTP and WebSocket
  const handleResponse = async (eventId, going) => {
    if (!groupId) return;
    
    const response = going ? 'going' : 'not_going';
    
    try {
      // Optimistic update
      setResponses(prev => {
        const ev = prev[eventId] || { attendees: [], userStatus: undefined };
        return { 
          ...prev, 
          [eventId]: { 
            ...ev, 
            userStatus: response 
          } 
        };
      });

      // Send via WebSocket for real-time updates to other users
      if (onEventResponse) {
        onEventResponse(eventId, response);
      }
      
      // Also send via HTTP as backup/persistence
      await respondToGroupEvent(groupId, eventId, going);
      
      console.log(`✅ Event response sent: ${response} for event ${eventId}`);
    } catch (err) {
      console.error('❌ Failed to respond to event:', err);
      
      // Revert optimistic update on error
      setResponses(prev => {
        const ev = prev[eventId] || { attendees: [], userStatus: undefined };
        return { 
          ...prev, 
          [eventId]: { 
            ...ev, 
            userStatus: undefined 
          } 
        };
      });
    }
  };

  // ✅ Enhanced name getter with fallback
  const getName = (userId, firstName = '', lastName = '') => {
    // Try to get from group members first
    const member = groupMembers?.find(gm => gm.id === userId);
    if (member) {
      return `${member.firstName || ''} ${member.lastName || ''}`.trim();
    }
    
    // Fallback to provided names
    if (firstName || lastName) {
      return `${firstName} ${lastName}`.trim();
    }
    
    return 'Unknown User';
  };

  if (!messages || messages.length === 0) {
    return (
      <div className="no-messages">
        <p>No messages yet. Start a conversation!</p>
      </div>
    );
  }

  return (
    <div className="message-list">
      {messages.map(message => {
        // ─── ✅ Enhanced Event bubble ───
        if (message.event || message.isEvent) {
          const event = message.event || message;
          const evState = responses[event.id] || { attendees: [], userStatus: undefined };
          const { attendees, userStatus } = evState;

          // Partition lists with enhanced user info
          const goingList = attendees.filter(r => r.response === 'going');
          const notGoingList = attendees.filter(r => r.response === 'not_going');

          return (
            <div
              key={`event-${event.id}-${message.tempId || ''}`}
              className="message event-message"
            >
              <div className="event-header">
                <div className="event-title"> {event.title}</div>
                <div className="event-creator">
                  by {event.creator ? 
                    `${event.creator.firstName} ${event.creator.lastName}` : 
                    getName(event.creatorId || message.senderId)
                  }
                </div>
              </div>
              
              <div className="event-description">{event.description}</div>
              <div className="event-time">
                 {new Date(event.eventTime).toLocaleString()}
              </div>

              {/* ✅ Enhanced Attendee Display */}
              <div className="event-attendees">
                {goingList.length > 0 && (
                  <div className="going-section">
                    <strong className="attendee-label">
                       Going ({goingList.length}):
                    </strong>
                    <div className="attendee-list">
                      {goingList.map(r => (
                        <div key={r.userId} className="attendee-item going">
                          <UserAvatar 
                            user={{ 
                              id: r.userId, 
                              firstName: r.firstName, 
                              lastName: r.lastName,
                              avatar: r.avatar 
                            }} 
                            size={24} 
                          />
                          <span className="attendee-name">
                            {getName(r.userId, r.firstName, r.lastName)}
                          </span>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

                {notGoingList.length > 0 && (
                  <div className="not-going-section">
                    <strong className="attendee-label">
                       Not Going ({notGoingList.length}):
                    </strong>
                    <div className="attendee-list">
                      {notGoingList.map(r => (
                        <div key={r.userId} className="attendee-item not-going">
                          <UserAvatar 
                            user={{ 
                              id: r.userId, 
                              firstName: r.firstName, 
                              lastName: r.lastName,
                              avatar: r.avatar 
                            }} 
                            size={24} 
                          />
                          <span className="attendee-name">
                            {getName(r.userId, r.firstName, r.lastName)}
                          </span>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

                {goingList.length === 0 && notGoingList.length === 0 && (
                  <div className="no-responses">
                    <em>No responses yet</em>
                  </div>
                )}
              </div>

              {/* ✅ Enhanced Response Buttons */}
              <div className="event-actions">
                {userStatus === undefined ? (
                  <div className="response-buttons">
                    <button 
                      className="response-btn going-btn"
                      onClick={() => handleResponse(event.id, true)}
                    >
                      ✅ Going
                    </button>
                    <button 
                      className="response-btn not-going-btn"
                      onClick={() => handleResponse(event.id, false)}
                    >
                      ❌ Not Going
                    </button>
                  </div>
                ) : (
                  <div className="user-response">
                    <div className={`response-status ${userStatus}`}>
                      {userStatus === 'going' ? 'You\'re going!' : 'You\'re not going'}
                    </div>
                    <button 
                      className="change-response-btn"
                      onClick={() => handleResponse(event.id, userStatus !== 'going')}
                    >
                      Change to {userStatus === 'going' ? 'Not Going' : 'Going'}
                    </button>
                  </div>
                )}
              </div>

              <div className="message-time">
                {new Date(message.createdAt).toLocaleString([], {
                  year: 'numeric',
                  month: 'short',
                  day: 'numeric',
                  hour: '2-digit',
                  minute: '2-digit'
                })}
              </div>
            </div>
          );
        }

        // ─── Normal message (unchanged) ───
        const isMine = message.senderId === currentUserId;
        const sender = isGroupChat
          ? groupMembers?.find(m => m.id === message.senderId) || message.sender
          : isMine
          ? null
          : receiver;

        return (
          <div
            key={message.id || message.tempId}
            className={`message ${isMine ? 'sent' : 'received'} ${message.isTemporary ? 'temporary' : ''}`}
          >
            {!isMine && sender && (
              <div className="message-avatar">
                <UserAvatar user={sender} size={40} />
              </div>
            )}
            <div className="message-content">
              {isGroupChat && !isMine && sender && (
                <div className="sender-name">
                  {sender.firstName} {sender.lastName}
                </div>
              )}
              <div className="message-text">{message.content}</div>
              <div className="message-time">
                {new Date(message.createdAt).toLocaleString([], {
                  year: 'numeric',
                  month: 'short',
                  day: 'numeric',
                  hour: '2-digit',
                  minute: '2-digit'
                })}
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
};



export default MessageList;

