import React, { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FaPlus } from 'react-icons/fa';
import useWebSocket from '../../hooks/useWebSocket';
import MessageList from '../../components/chat/MessageList';
import MessageInput from '../../components/chat/MessageInput';
import GroupCreationModal from '../../components/chat/GroupCreationModal';
import EventCreationModal from '../../components/chat/EventCreationModal';
import GroupMembersModal from '../../components/chat/GroupMembersModal';
import GroupDetailsModal from '../../components/chat/GroupDetailsModal';
import { leaveGroup } from '../../api/groups';
import './GroupChat.css';
import { getCurrentUserId } from '../../api/auth';
import {
  getGroupDetail,
  getGroupMembers,
  getGroupConversations,
  createGroup,
  getGroupMessages,
  getGroupEvents,
  getGroupEvent
} from '../../api/groups';
import UserAvatar from '../../components/users/UserAvatar';

const NAME_MAX = 20;   // max group name length
const DESC_MAX = 25;  // max group description length

const normalizeMessage = (msg) => {
  if (!msg) return null;

  const sender = msg.sender
    ? {
        id: msg.senderId,
        firstName: msg.sender.firstName || '',
        lastName: msg.sender.lastName || '',
        avatar: msg.sender.avatar || ''
      }
    : null;

  let createdAt = msg.createdAt;
  try {
    if (typeof createdAt === 'string') createdAt = new Date(createdAt);
    if (createdAt instanceof Date) createdAt = createdAt.toISOString();
    else createdAt = new Date().toISOString();
  } catch {
    createdAt = new Date().toISOString();
  }

  return {
    ...msg,
    id: msg.id || null,
    senderId: msg.senderId,
    groupId: msg.groupId || null,
    content: msg.content,
    createdAt,
    sender
  };
};

const GroupChat = () => {
  const { groupId } = useParams();
  const navigate = useNavigate();
  const currentGroupId = groupId ? parseInt(groupId) : null;

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [currentUserId, setCurrentUserId] = useState(null);
  const [chatMessages, setChatMessages] = useState([]);
  const [group, setGroup] = useState(null);
  const [conversations, setConversations] = useState([]);
  const [searchTerm, setSearchTerm] = useState('');
  const [showGroupModal, setShowGroupModal] = useState(false);
  const [groupMembers, setGroupMembers] = useState([]);
  const [showEventModal, setShowEventModal] = useState(false);
  const [showGroupDetails, setShowGroupDetails] = useState(false);
  const [isMembersOpen, setIsMembersOpen] = useState(false);

  const messagesEndRef = useRef(null);
  const { sendMessage: wsSendMessage } = useWebSocket();

  const handleGroupHeaderClick = () => setShowGroupDetails(true);

  // WebSocket updates
  useEffect(() => {
    const handleWebSocketMessage = (event) => {
      const data = event.detail;
      if (!currentGroupId) return;

      switch (data.type) {
        case 'group_message': {
          if (data.payload.groupId === currentGroupId) {
            const normalizedMsg = normalizeMessage(data.payload);
            if (normalizedMsg) {
              setChatMessages((prev) => {
                const withoutTemp = prev.filter((m) => m.tempId !== data.payload.tempId);
                const isDuplicate = withoutTemp.some((m) => m.id === normalizedMsg.id);
                return isDuplicate ? withoutTemp : [...withoutTemp, normalizedMsg];
              });
            }
          }

          const { groupId, content, createdAt } = data.payload || {};
          if (groupId) {
            setConversations((prev) => {
              const list = Array.isArray(prev) ? [...prev] : [];
              const idx = list.findIndex((c) => c?.isGroup && c.id === groupId);
              const lastTimeISO =
                typeof createdAt === 'string' ? createdAt : new Date(createdAt).toISOString();
              if (idx !== -1) {
                const conv = { ...list[idx] };
                conv.lastMessage = content || conv.lastMessage;
                conv.lastTime = lastTimeISO;
                const viewingThisGroup = currentGroupId === conv.id;
                conv.unread = viewingThisGroup ? 0 : (conv.unread || 0) + 1;
                list.splice(idx, 1);
                return [conv, ...list];
              }
              return list;
            });
          }
          break;
        }

        case 'event_created': {
          if (data.payload.groupId === currentGroupId) {
            const eventMessage = {
              id: data.payload.id,
              senderId: data.payload.creator.id,
              groupId: data.payload.groupId,
              isEvent: true,
              event: data.payload,
              createdAt: data.payload.createdAt,
              sender: {
                id: data.payload.creator.id,
                firstName: data.payload.creator.firstName,
                lastName: data.payload.creator.lastName,
                avatar: data.payload.creator.avatar
              }
            };

            setChatMessages((prev) => {
              const isDuplicate = prev.some((m) => m.isEvent && m.id === eventMessage.id);
              return isDuplicate ? prev : [...prev, eventMessage];
            });
          }

          const { groupId, title, createdAt } = data.payload || {};
          if (groupId) {
            setConversations((prev) => {
              const list = Array.isArray(prev) ? [...prev] : [];
              const idx = list.findIndex((c) => c?.isGroup && c.id === groupId);
              const lastTimeISO =
                typeof createdAt === 'string' ? createdAt : new Date(createdAt).toISOString();
              if (idx !== -1) {
                const conv = { ...list[idx] };
                conv.lastMessage = `📅 ${title}`;
                conv.lastTime = lastTimeISO;
                const viewingThisGroup = currentGroupId === conv.id;
                conv.unread = viewingThisGroup ? 0 : (conv.unread || 0) + 1;
                list.splice(idx, 1);
                return [conv, ...list];
              }
              return list;
            });
          }
          break;
        }

        case 'event_response': {
          if (data.payload.groupId === currentGroupId) {
            setChatMessages((prev) =>
              prev.map((msg) =>
                msg.isEvent && msg.id === data.payload.id ? { ...msg, event: data.payload } : msg
              )
            );
          }
          break;
        }

        case 'group_created': {
          const newGroup = data.payload;
          if (!newGroup) break;
          setConversations((prev) => {
            // your code reloaded the page—keeping it
            window.location.reload();
            const filtered = prev.filter(
              (g) => g.name !== newGroup.name || !g.id.toString().startsWith('temp')
            );
            if (filtered.some((g) => g.id === newGroup.id)) return filtered;
            return [newGroup, ...filtered];
          });
          break;
        }

        default:
          break;
      }
    };

    window.addEventListener('websocketMessage', handleWebSocketMessage);
    return () => window.removeEventListener('websocketMessage', handleWebSocketMessage);
  }, [currentGroupId]);

  // Fetch current user ID
  useEffect(() => {
    const fetchCurrentUserId = async () => {
      try {
        const id = await getCurrentUserId();
        setCurrentUserId(id);
      } catch {
        setError('Authentication error - please login again');
        navigate('/login');
      }
    };
    fetchCurrentUserId();
  }, [navigate]);

  // Auto-scroll to bottom
  useEffect(() => {
    if (messagesEndRef.current) {
      messagesEndRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [chatMessages]);

  // Load group details/messages/events
  useEffect(() => {
    if (!currentGroupId || !currentUserId) return;

    (async () => {
      try {
        setLoading(true);
        const [grp, members, msgs] = await Promise.all([
          getGroupDetail(currentGroupId),
          getGroupMembers(currentGroupId),
          getGroupMessages(currentGroupId)
        ]);

        setGroup(grp);
        setGroupMembers(members);

        const normalizedMessages = (Array.isArray(msgs) ? msgs : [])
          .map(normalizeMessage)
          .filter((m) => m && !m.isEvent);

        try {
          const rawEvents = await getGroupEvents(currentGroupId);
          const enrichedEventMessages = await Promise.all(
            (Array.isArray(rawEvents) ? rawEvents : []).map(async (e) => {
              const fullEvent = await getGroupEvent(currentGroupId, e.id);
              return {
                id: fullEvent.id,
                senderId: fullEvent.creatorId,
                groupId: currentGroupId,
                isEvent: true,
                event: fullEvent,
                createdAt: fullEvent.createdAt,
                sender: {
                  id: fullEvent.creator?.id || fullEvent.creatorId,
                  firstName: fullEvent.creator?.firstName || '',
                  lastName: fullEvent.creator?.lastName || '',
                  avatar: fullEvent.creator?.avatar || ''
                }
              };
            })
          );

          const combined = [...normalizedMessages, ...enrichedEventMessages];

          // Dedupe + sort by time
          const seen = new Set();
          const deduped = [];
          combined.forEach((m) => {
            const key = m.isEvent ? `event-${m.id}` : `msg-${m.id || m.tempId}`;
            if (!seen.has(key)) {
              seen.add(key);
              deduped.push(m);
            }
          });

          setChatMessages(deduped.sort((a, b) => new Date(a.createdAt) - new Date(b.createdAt)));
        } catch (eventErr) {
          console.error('Error loading events:', eventErr);
          setChatMessages(normalizedMessages);
        }
      } catch (err) {
        console.error('Error loading group chat:', err);
        setError('Failed to load group chat');
      } finally {
        setLoading(false);
      }
    })();
  }, [currentGroupId, currentUserId]);

  // Load conversation list
  useEffect(() => {
    if (!currentUserId) return;
    (async () => {
      try {
        const data = await getGroupConversations();
        setConversations(data || []);
      } catch {
        setError('Failed to load group conversations');
      }
    })();
  }, [currentUserId]);

  // Send a message
  const handleSend = (content) => {
    if (!currentUserId || !content.trim() || !currentGroupId) return;

    const tempId = Date.now();
    const tempMessage = {
      tempId,
      senderId: currentUserId,
      groupId: currentGroupId,
      content,
      createdAt: new Date().toISOString(),
      isTemporary: true,
      sender: {
        id: currentUserId,
        firstName: 'You',
        lastName: '',
        avatar: ''
      }
    };

    setChatMessages((prev) => [...prev, tempMessage]);

    // Optimistically bump the convo in the sidebar
    setConversations((prev) => {
      const list = Array.isArray(prev) ? [...prev] : [];
      const idx = list.findIndex((c) => c?.isGroup && c.id === currentGroupId);
      if (idx !== -1) {
        const conv = { ...list[idx] };
        conv.lastMessage = content;
        conv.lastTime = tempMessage.createdAt;
        conv.unread = 0;
        list.splice(idx, 1);
        return [conv, ...list];
      }
      const newConv = {
        id: currentGroupId,
        name: group?.name || 'Group',
        avatar: '',
        lastMessage: content,
        lastTime: tempMessage.createdAt,
        unread: 0,
        isGroup: true
      };
      return [newConv, ...list];
    });

    wsSendMessage({
      type: 'group_message',
      groupId: currentGroupId,
      content,
      tempId
    });
  };

  const handleLeaveGroup = async () => {
    if (!window.confirm('Are you sure you want to leave this group?')) {
      return;
    }
  
    try {
      await leaveGroup(currentGroupId);
      // Show success message and redirect
      setError('You have left the group');
      setTimeout(() => {
        navigate('/group-chat');
      }, 0);
    } catch (err) {
      setError('Failed to leave group: ' + err.message);
    }
  };
  

  // Create a group (with simple limits)
  const handleCreateGroup = async (groupData) => {
    try {
      const name = (groupData?.name || '').trim();
      const description = (groupData?.description || '').trim();
      const invitedUserIds = Array.isArray(groupData?.invitedUserIds)
        ? groupData.invitedUserIds
        : [];
      const isPublic = !!groupData?.isPublic;

      if (!name) {
        setError('Please enter a group name.');
        return;
      }
      if (name.length > NAME_MAX) {
        setError(`Group name must be at most ${NAME_MAX} characters.`);
        return;
      }
      if (description.length > DESC_MAX) {
        setError(`Group description must be at most ${DESC_MAX} characters.`);
        return;
      }

      await createGroup({
        name: name.slice(0, NAME_MAX),
        description: description.slice(0, DESC_MAX),
        invitedUserIds,
        isPublic
      });

      setShowGroupModal(false);
      window.location.reload();
    } catch (err) {
      console.error('Error creating group:', err);
      setError('Failed to create group. Please try again.');
    }
  };

  const handleCreateEvent = (eventData) => {
    setShowEventModal(false);
    wsSendMessage({
      type: 'group_message',
      groupId: currentGroupId,
      isEvent: true,
      event: eventData,
      tempId: Date.now()
    });
  };

  const handleEventResponse = (eventId, response) => {
    wsSendMessage({ type: 'event_response', eventId, response });
  };

  const filteredConvs = (conversations || []).filter((c) =>
    c.name.toLowerCase().includes(searchTerm.toLowerCase())
  );

  const openMembers = () => setIsMembersOpen(true);
  const closeMembers = () => setIsMembersOpen(false);

  const refreshMembers = async () => {
    try {
      const members = await getGroupMembers(currentGroupId);
      setGroupMembers(members || []);
    } catch (err) {
      console.error('Failed to refresh members', err);
    }
  };

  if (!currentUserId) return <div className="group-loading">Loading user information...</div>;
  if (loading && currentGroupId) return <div className="group-loading">Loading group chat...</div>;

  const isOwner = currentUserId && group && group.creatorId === currentUserId;

  return (
    <div className="group-container">
      {/* Left sidebar */}
      <div className="conversation-sidebar">
        <div className="sidebar-header">
          <h2>Groups</h2>
          <div className="search-container">
            <input
              type="text"
              placeholder="Search groups..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
            />
            <button
              className="create-group-button"
              onClick={() => setShowGroupModal(true)}
              title="Create new group"
            >
              <FaPlus />
            </button>
          </div>
        </div>

        <div className="conversation-list">
          {filteredConvs.map((conv) => (
            <div
              key={conv.id}
              className={`conversation-item ${conv.id === currentGroupId ? 'active' : ''}`}
              onClick={() => navigate(`/group-chat/${conv.id}`)}
            >
              <UserAvatar user={conv} size={48} isGroup />
              <div className="conversation-info">
                <div className="conversation-name">
                  {conv.name}
                  <span className="group-badge">Group</span>
                </div>
                <div className="conversation-preview">{conv.lastMessage || 'No messages'}</div>
              </div>
              <div className="conversation-meta">
                <div className="conversation-time">
                  {conv.lastTime
                    ? new Date(conv.lastTime).toLocaleTimeString([], {
                        hour: '2-digit',
                        minute: '2-digit'
                      })
                    : '--:--'}
                </div>
                {conv.unread > 0 && <div className="unread-count">{conv.unread}</div>}
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Main chat area */}
      <div className="main-chat-area">
        {currentGroupId ? (
          <>
            <div
              className="chat-header"
              style={{ cursor: 'pointer' }}
            >
              <Link to="/group-chat" className="back-button">
                ←
              </Link>

              {group && (
                <>
                  <UserAvatar user={group} size={48} isGroup />
                  <div className="receiver-info">
                    <h2>{group.name}</h2>
                    <div className="group-members">
                      {groupMembers.slice(0, 3).map((m, i) => (
                        <span key={m.id}>
                          {m.firstName}
                          {i < groupMembers.length - 1 ? ', ' : ''}
                        </span>
                      ))}
                      {groupMembers.length > 3 && (
                        <span>+{groupMembers.length - 3} more</span>
                      )}
                    </div>
                  </div>
                </>
              )}

              {/* Actions in header */}
              <div className="chat-header-actions">
              <button className="manage-members" onClick={openMembers}>
                {isOwner ? "Manage Members" : "Invite Members"}
              </button>
                {!isOwner && (
                  <button
                    className="leave-group-btn"
                    onClick={handleLeaveGroup}
                    title="Leave group"
                  >
                    Leave Group
                  </button>
                )}
                <button className = "leave-group-btn" onClick={handleGroupHeaderClick}>Details</button>
              </div>

              <GroupDetailsModal
                isOpen={showGroupDetails}
                onClose={() => setShowGroupDetails(false)}
                group={group}
                members={groupMembers}
              />
            </div>

            <div className="message-thread-container">
              <MessageList
                messages={chatMessages}
                currentUserId={currentUserId}
                isGroupChat
                groupMembers={groupMembers}
                groupId={currentGroupId}
                onEventResponse={handleEventResponse}
              />
              <div ref={messagesEndRef} />
            </div>

            <div className="message-input-container">
              <MessageInput onSend={handleSend} onCreateEvent={() => setShowEventModal(true)} />
            </div>
          </>
        ) : (
          <div className="no-conversation">
            <h3>Select a group to start chatting</h3>
          </div>
        )}
      </div>

      {/* Modals */}
      <GroupCreationModal
        isOpen={showGroupModal}
        onClose={() => setShowGroupModal(false)}
        onCreateGroup={handleCreateGroup}
        currentUserId={currentUserId}
        nameMax={NAME_MAX}
        descMax={DESC_MAX}
      />

      <EventCreationModal
        isOpen={showEventModal}
        onClose={() => setShowEventModal(false)}
        onCreate={handleCreateEvent}
      />

      <GroupMembersModal
        isOpen={isMembersOpen}
        onClose={closeMembers}
        groupId={currentGroupId}
        currentMembers={groupMembers}
        onSaved={() => {
          closeMembers();
          refreshMembers();
        }}
        isOwner={isOwner}   
      />


      {error && (
        <div className="error-banner">
          {error}
          <button onClick={() => setError('')} className="close-error">
            ×
          </button>
        </div>
      )}
    </div>
  );
};

export default GroupChat;
