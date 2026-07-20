import React from 'react';
import { Link } from 'react-router-dom';

const GroupInviteNotification = ({ notification }) => {
  return (
    <div className="group-invite-notification">
      <div className="notification-content">
        <p>
          <strong>{notification.sender.firstName}</strong> invited you to join a group
        </p>
        <div className="action-buttons">
          <Link 
            to={`/group-chat/${notification.groupId}`}
            className="view-group-btn"
          >
            View Group
          </Link>
        </div>
      </div>
    </div>
  );
};

// Make sure to export as default
export default GroupInviteNotification;