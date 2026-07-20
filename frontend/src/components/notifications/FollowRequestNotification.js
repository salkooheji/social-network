import React from 'react';

const getNotificationId = (n) => {
  // Check each possible ID field, including 0 as valid
  if (n?.id !== undefined && n?.id !== null) return n.id;
  if (n?.notification_id !== undefined && n?.notification_id !== null) return n.notification_id;
  if (n?.payload?.id !== undefined && n?.payload?.id !== null) return n.payload.id;
  if (n?.request_id !== undefined && n?.request_id !== null) return n.request_id;
  return null;
};

const FollowRequestNotification = ({ notification, onAction }) => {
  const handleAction = (action) => {
    console.log('Follow request action:', action, notification);
    
    const id = getNotificationId(notification);
    
    if (!id) {
      console.error('Missing notification ID for follow_request', notification);
      return;
    }
    
    onAction(action, id);
  };

  return (
    <div className="follow-request-notification">
      <div className="notification-content">
        <p>
          <strong>{notification?.sender?.firstName || 'Someone'}</strong> wants to follow you
        </p>
        <div className="action-buttons">
          <button className="accept-btn" onClick={() => handleAction('accept')}>Accept</button>
          <button className="reject-btn" onClick={() => handleAction('reject')}>Reject</button>
        </div>
      </div>
    </div>
  );
};

export default FollowRequestNotification;