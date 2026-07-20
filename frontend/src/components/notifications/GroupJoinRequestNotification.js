import React, { useState } from 'react';
import UserAvatar from '../users/UserAvatar';
import { useNotifications } from '../../context/NotificationContext';

const GroupJoinRequestNotification = ({ notification, onAction }) => {
  const [loading, setLoading] = useState(false);
  const { respondToJoinRequest } = useNotifications();

  // Direct access to the unified structure
  const { request_id, group_id, sender: user } = notification;
  const { firstName, lastName } = user || notification;

  console.log(firstName,lastName,request_id,group_id)
  const handleAction = async (action) => {
    if (loading) return;
    setLoading(true);

    try {
      if (!request_id) {
        console.error('Missing join request ID for notification', notification.id);
        setLoading(false);
        return;
      }

      await respondToJoinRequest(notification.id, action, group_id, request_id);
      onAction?.(notification.id, action);
    } catch (err) {
      console.error('Failed to respond to join request:', err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="group-join-request-notification">
      <div className="notification-content" style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        <div style={{ flex: 1 }}>
          <p>
            <strong>{firstName} {lastName}</strong> requested to join your group.
          </p>
        </div>
        <div className="action-buttons" style={{ display: 'flex', gap: 8 }}>
          <button className="accept-btn" onClick={() => handleAction('accept')} disabled={loading}>
            Accept
          </button>
          <button className="reject-btn" onClick={() => handleAction('reject')} disabled={loading}>
            Reject
          </button>
        </div>
      </div>
    </div>
  );
};

export default GroupJoinRequestNotification;