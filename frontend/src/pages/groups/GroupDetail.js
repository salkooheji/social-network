// src/pages/groups/GroupDetail.js
import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  getGroupDetail,
  getGroupMessages,
  getGroupMembers,
  getGroupRequests,
  inviteToGroup,
  acceptJoinRequest,
  rejectJoinRequest
} from '../../api/groups';
import GroupMembersModal from '../../components/chat/GroupMembersModal';
import { useAuth } from '../../context/AuthContext';
import './GroupDetail.css';

// ----- helpers to tolerate different API shapes -----
const unwrap = (v) => (v && v.data !== undefined ? v.data : v);
const toArray = (v) => {
  const u = unwrap(v);
  if (Array.isArray(u)) return u;
  if (Array.isArray(u?.messages)) return u.messages;
  if (Array.isArray(u?.items)) return u.items;
  if (Array.isArray(u?.results)) return u.results;
  if (Array.isArray(u?.rows)) return u.rows;
  return [];
};

const normGroup = (g) => {
  const u = unwrap(g) || {};
  return {
    id: u.id ?? u.group_id ?? u.uuid,
    name: u.name ?? '',
    description: u.description ?? '',
    creatorId: u.creatorId ?? u.creator_id ?? u.owner_id ?? u.user_id ?? null,
    isPublic: u.isPublic ?? (u.is_public !== undefined ? !!u.is_public : true),
    ...u,
  };
};

const fullName = (src) => {
  const fn = src?.firstName ?? src?.first_name ?? src?.given_name ?? '';
  const ln = src?.lastName ?? src?.last_name ?? src?.family_name ?? '';
  const name = [fn, ln].filter(Boolean).join(' ');
  return name || src?.name || src?.username || 'Unknown';
};

const normMember = (m) => ({
  id: m.id ?? m.user_id ?? m.member_id ?? m.uuid,
  firstName: m.firstName ?? m.first_name ?? '',
  lastName: m.lastName ?? m.last_name ?? '',
  avatar: m.avatar ?? m.image ?? m.photo ?? null,
  ...m,
});

const normRequest = (r) => {
  const u = unwrap(r) || {};
  const user =
    u.user ??
    u.requester ??
    { firstName: u.first_name, lastName: u.last_name, avatar: u.avatar };
  return {
    id: u.id ?? u.request_id ?? u.uuid,
    user: {
      firstName: user?.firstName ?? user?.first_name ?? '',
      lastName: user?.lastName ?? user?.last_name ?? '',
      avatar: user?.avatar ?? user?.image ?? user?.photo ?? null,
      name: fullName(user),
    },
    ...u,
  };
};

const normMessage = (m) => {
  const sender =
    m.sender ??
    m.user ??
    m.author ??
    { firstName: m.senderFirstName, lastName: m.senderLastName, name: m.sender_name };

  const name =
    m.senderName ??
    m.sender_name ??
    fullName(sender);

  return {
    id: m.id ?? m.message_id ?? m.uuid,
    senderId: m.senderId ?? m.sender_id ?? m.user_id ?? m.author_id ?? null,
    senderName: name,
    content: m.content ?? m.text ?? m.message ?? '',
    createdAt: m.createdAt ?? m.created_at ?? m.created ?? null,
    ...m,
  };
};

// ----------------------------------------------------

export default function GroupDetail() {
  const { groupId } = useParams();
  const [group, setGroup] = useState(null);
  const [messages, setMessages] = useState([]);
  const [members, setMembers] = useState([]);
  const [joinRequests, setJoinRequests] = useState([]);
  const [membersLoading, setMembersLoading] = useState(true);
  const [isMembersOpen, setIsMembersOpen] = useState(false);
  const [loadingRequests, setLoadingRequests] = useState(false);
  const [error, setError] = useState('');

  const { user } = useAuth();

  useEffect(() => {
    loadGroupData();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [groupId, user?.id]);

  const loadGroupData = async () => {
    try {
      setError('');
      // 1) group + messages
      const [groupRaw, messagesRaw] = await Promise.all([
        getGroupDetail(groupId),
        getGroupMessages(groupId),
      ]);

      const g = normGroup(groupRaw);
      setGroup(g);

      // normalize + sort messages (oldest first)
      const msgs = toArray(messagesRaw).map(normMessage)
        .sort((a, b) => (new Date(a.createdAt) - new Date(b.createdAt)));
      setMessages(msgs);

      // 2) members
      setMembersLoading(true);
      const membersRaw = await getGroupMembers(groupId);
      const m = toArray(membersRaw).map(normMember);
      setMembers(m);

      // 3) requests if owner
      if (user && g && g.creatorId && Number(g.creatorId) === Number(user.id)) {
        setLoadingRequests(true);
        const reqRaw = await getGroupRequests(groupId);
        const reqs = toArray(reqRaw).map(normRequest);
        setJoinRequests(reqs);
      } else {
        setJoinRequests([]);
      }
    } catch (err) {
      console.error('Failed to load group data', err);
      setError('Failed to load group data');
    } finally {
      setMembersLoading(false);
      setLoadingRequests(false);
    }
  };

  const handleAcceptRequest = async (requestId) => {
    try {
      await acceptJoinRequest(groupId, requestId);
      await loadGroupData();
    } catch (err) {
      console.error('Failed to accept request', err);
      setError('Failed to accept join request');
    }
  };

  const handleRejectRequest = async (requestId) => {
    try {
      await rejectJoinRequest(groupId, requestId);
      setJoinRequests(prev => prev.filter(req => req.id !== requestId));
    } catch (err) {
      console.error('Failed to reject request', err);
      setError('Failed to reject join request');
    }
  };

  if (!group) return <div className="loading-group">Loading group...</div>;

  const isOwner = user && group && Number(group.creatorId) === Number(user.id);
  const isMember = user && members.some(m => Number(m.id) === Number(user.id));

  const openMembers = () => setIsMembersOpen(true);
  const closeMembers = () => setIsMembersOpen(false);

  return (
    <div className="group-detail">
      <div className="group-detail-header">
        <div>
          <h2>{group.name}</h2>
          <p>{group.description}</p>
        </div>

        <div className="group-detail-actions">
          {isOwner && (
            <button className="members-btn" onClick={openMembers}>
              Manage Group ({members.length})
            </button>
          )}

          {!isMember && group.isPublic && (
            <button
              className="join-btn"
              onClick={() => {
                // TODO: implement request-to-join API
              }}
            >
              Request to Join
            </button>
          )}
        </div>
      </div>

      {error && <div className="error-message">{error}</div>}

      {/* Join requests for owner */}
      {isOwner && joinRequests.length > 0 && (
        <div className="join-requests-section">
          <h3>Join Requests ({joinRequests.length})</h3>
          <div className="requests-list">
            {joinRequests.map(request => (
              <div key={request.id} className="request-item">
                <div className="requester-info">
                  <img
                    src={request.user.avatar || '/default-avatar.png'}
                    alt={request.user.name}
                    className="requester-avatar"
                    onError={(e) => { e.currentTarget.src = '/default-avatar.png'; }}
                  />
                  <span className="requester-name">
                    {request.user.firstName} {request.user.lastName}
                  </span>
                </div>
                <div className="request-actions">
                  <button
                    onClick={() => handleAcceptRequest(request.id)}
                    className="accept-btn"
                  >
                    Accept
                  </button>
                  <button
                    onClick={() => handleRejectRequest(request.id)}
                    className="reject-btn"
                  >
                    Reject
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Members preview */}
      <div className="group-members-preview">
        <h3>Members ({members.length})</h3>
        {membersLoading ? (
          <div>Loading members...</div>
        ) : members.length === 0 ? (
          <div>No members yet</div>
        ) : (
          <div className="members-list-inline">
            {members.map(m => (
              <div key={m.id} className="member-chip">
                <img
                  src={m.avatar || '/default-avatar.png'}
                  alt={`${m.firstName} ${m.lastName}`}
                  className="member-avatar"
                  onError={(e) => { e.currentTarget.src = '/default-avatar.png'; }}
                />
                <span>{m.firstName} {m.lastName}</span>
                {Number(m.id) === Number(group.creatorId) && (
                  <span className="creator-badge">Creator</span>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Group messages */}
      <div className="group-messages">
        <h3>Messages ({messages.length})</h3>
        {messages.length === 0 ? (
          <div className="no-messages">No messages yet</div>
        ) : (
          messages.map(m => (
            <div key={m.id} className="message-item">
              <strong>{m.senderName}:</strong> {m.content}
              {m.createdAt && (
                <span className="message-time">
                  {' '}· {new Date(m.createdAt).toLocaleString()}
                </span>
              )}
            </div>
          ))
        )}
      </div>

      {/* Group Members Modal */}
      <GroupMembersModal
        isOpen={isMembersOpen}
        onClose={closeMembers}
        groupId={parseInt(groupId, 10)}
        currentMembers={members}
        onSaved={() => {
          closeMembers();
          loadGroupData();
        }}
      />
    </div>
  );
}
