import React, { useRef } from 'react';
import UserAvatar from '../users/UserAvatar';
import { useNotifications } from '../../context/NotificationContext';
import FollowRequestNotification from './FollowRequestNotification';
import GroupInviteNotification from './GroupInviteNotification';
import CommentNotification from './CommentNotification';
import GroupJoinRequestNotification from './GroupJoinRequestNotification';
import { useNavigate } from 'react-router-dom';


const getNotificationId = (n) => {
  // Check each possible ID field, including 0 as valid
  if (n?.id !== undefined && n?.id !== null) return n.id;
  if (n?.notification_id !== undefined && n?.notification_id !== null) return n.notification_id;
  if (n?.payload?.id !== undefined && n?.payload?.id !== null) return n.payload.id;
  if (n?.request_id !== undefined && n?.request_id !== null) return n.request_id;
  return null;
};

// returns Date or null
const parseDate = (value) => {
  if (value == null) return null;

  let d = null;
  if (typeof value === 'number') {
    d = new Date(value > 1e12 ? value : value * 1000); // ms vs sec
  } else if (typeof value === 'string') {
    let s = value.trim();
    // make "YYYY-MM-DD HH:mm:ss" Safari-safe
    if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(:\d{2})?$/.test(s)) s = s.replace(' ', 'T');
    let parsed = Date.parse(s);
    if (isNaN(parsed)) parsed = Date.parse(s + 'Z'); // last resort assume UTC
    if (!isNaN(parsed)) d = new Date(parsed);
  } else if (value && typeof value === 'object') {
    if (typeof value.toDate === 'function') d = value.toDate(); // Firestore
    else if (typeof value.seconds === 'number') d = new Date(value.seconds * 1000);
    else if ('$date' in value) return parseDate(value.$date); // Mongo-style
  }

  if (!d || isNaN(d.getTime())) return null;
  if (d.getFullYear() < 1971) return null; // guard Go zero-time
  return d;
};

const formatExact = (d) => {
  const months = ['jan','feb','mar','apr','may','jun','jul','aug','sep','oct','nov','dec'];
  const day = d.getDate(); // no leading zero
  const month = months[d.getMonth()];
  const year = d.getFullYear();
  let hours = d.getHours();
  const minutes = String(d.getMinutes()).padStart(2, '0');
  const ampm = hours >= 12 ? 'PM' : 'AM';
  hours = hours % 12 || 12;
  return `${day} ${month} ${year}, ${hours}:${minutes} ${ampm}`;
};
/* -------------------------------- */

const NotificationItem = ({ notification, onAction, onFollowAction }) => {
  const { markNotificationAsRead } = useNotifications();
  const navigate = useNavigate();
  const notificationId = getNotificationId(notification);
  console.log('notificationID:', notificationId, notification);

  // Remember the moment this item first appeared if server time is missing
  const clientReceivedAtRef = useRef(null);

  const raw = (
    notification?.created_at ??
    notification?.createdAt ??
    notification?.timestamp ??
    notification?.time ??
    notification?.date ??
    notification?.payload?.created_at ??
    notification?.payload?.createdAt ??
    notification?.payload?.timestamp ??
    notification?.payload?.time ??
    notification?.payload?.date ??
    null
  );
  const serverDate = parseDate(raw);

  if (!clientReceivedAtRef.current) {
    clientReceivedAtRef.current = serverDate || new Date();
  }
  // Prefer server time if valid; otherwise show the memoized "now"
  const dateToShow = serverDate || clientReceivedAtRef.current;
  const displayTime = formatExact(dateToShow);

  const handleClick = () => {

    if (!(notification.is_read ?? notification.isRead) && notificationId) {
      markNotificationAsRead(notificationId);
      console.log('marked as read:', notificationId);
    }

    if (notification.type === 'message' && notification.sender?.id) {
      navigate(`/chat/${notification.sender.id}`);
    }
    if (notification.type === 'group_message' && notification.groupId) {
      navigate(`/group-chat/${notification.groupId}`);
    }
    if (notification.type === 'group_invite') {
      navigate('/groups/invitations');
    }
  };


  const handleFollowAction = (action, idFromChild) => {
    console.log('Follow action received:', action, idFromChild);
    
    const id = idFromChild || notificationId;
    if (!id) {
      console.error('Missing notification id in NotificationItem', notification);
      return;
    }
    
    if (onFollowAction) {
      console.log('Calling onFollowAction with:', id, action);
      onFollowAction(id, action);
    } else {
      console.error('onFollowAction is not defined');
    }
  };

  const getUser = () => {
    switch (notification.type) {
      case 'group_join_request':
        return notification.payload?.user || {};
      case 'group_message':
      case 'message':
      case 'follow_request':
      case 'group_invite':
      case 'comment':
        return notification.sender || {};
      default:
        return {};
    }
  };

  const user = getUser();
  const userName = user.firstName || user.lastName ? `${user.firstName} ${user.lastName}` : 'Someone';

  const renderContent = () => {
    switch (notification.type) {
      case 'follow_request':
        return <FollowRequestNotification notification={notification} onAction={handleFollowAction} />;
      case 'group_invite':
        return <GroupInviteNotification notification={notification} onAction={onAction} />;
      case 'comment':
        return <CommentNotification notification={notification} onClick={handleClick} />;
      case 'group_join_request':
        return <GroupJoinRequestNotification notification={notification} onAction={onAction} />;
      case 'message':
        return (
          <div className="notification-content">
            <p><strong>{userName}</strong> sent you a private message.</p>
            <div className="notification-time">{displayTime}</div>
          </div>
        );
      case 'group_message':
        return (
          <div className="notification-content">
            <p><strong>{userName}</strong> sent a message in a group chat.</p>
            <div className="notification-time">{displayTime}</div>
          </div>
        );
      default:
        return (
          <div className="notification-content">
            <p>{notification.content}</p>
            <div className="notification-time">{displayTime}</div>
          </div>
        );
    }
  };

  return (
    <div className={`notification-item ${(notification.is_read ?? notification.isRead) ? 'read' : 'unread'}`} onClick={handleClick}>
      <UserAvatar user={user} size={40} />
      {renderContent()}
    </div>
  );
};

export default NotificationItem;