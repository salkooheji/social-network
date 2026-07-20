import React, { createContext, useContext, useState, useEffect } from 'react';
import { getNotifications, markAsRead, respondToFollow as apiRespondToFollow } from '../api/notifications';
import * as api from '../api/groups';
import useWebSocket from '../hooks/useWebSocket';
import { useAuth } from './AuthContext';

const NotificationContext = createContext();

export function NotificationProvider({ children }) {
  const [notifications, setNotifications] = useState([]);
  const [unreadCount, setUnreadCount] = useState(0);

  const { isAuthenticated, loading } = useAuth();
  const { wsSingleton } = useWebSocket();

  const computeUnread = (arr) =>
    arr.filter(n => !(n.isRead ?? n.is_read)).length;

  const fetchNotifications = async () => {
    try {
      // If your getNotifications already sends credentials that's fine;
      // if not, consider swapping to a direct fetch with credentials: 'include'.
      const data = await getNotifications();
      const arr = Array.isArray(data) ? data : [];
      console.log('notis: ', arr);
      setNotifications(arr);
      setUnreadCount(computeUnread(arr));
    } catch (err) {
      if (err.message !== 'No authentication token') {
        console.error('Error fetching notifications:', err);
      }
      setNotifications([]);
      setUnreadCount(0);
    }
  };

  useEffect(() => {
    if (loading || !isAuthenticated) return;
    fetchNotifications();
    // Safety net: refresh whenever the window regains focus, so
    // notifications appear even if a live push was missed.
    const onFocus = () => fetchNotifications();
    window.addEventListener('focus', onFocus);
    return () => window.removeEventListener('focus', onFocus);
  }, [loading, isAuthenticated]);

  const addNotification = (notification) => {
    // Dedupe on id to avoid double (WS + initial fetch)
    setNotifications(prev => {
      if (!notification || notification.id == null) return prev;
      if (prev.some(n => n.id === notification.id)) return prev;
      return [notification, ...prev];
    });
    // Only bump unread if not already read
    const isRead = notification?.isRead ?? notification?.is_read ?? false;
    if (!isRead) setUnreadCount(prev => prev + 1);
  };

  const markNotificationAsRead = async (id) => {
    try {
      await markAsRead(id);
      setNotifications(prev =>
        prev.map(n => (n.id === id ? { ...n, isRead: true, is_read: true } : n))
      );
      setUnreadCount(prev => Math.max(0, prev - 1));
    } catch (err) {
      console.error('Error marking notification as read:', err);
    }
  };

 // ✅ Accept/Reject follow request using the API function
const respondToFollow = async (notificationId, action) => {
  // Normalize action so backend always understands it
  let act = String(action || '').toLowerCase().trim();
  if (['accept', 'accepted', 'approve', 'approved'].includes(act)) act = 'accept';
  else act = 'reject';

  try {
    // Use the API function instead of direct fetch
    await apiRespondToFollow(notificationId, act);

    // Success: remove from local list and adjust unread
    setNotifications(prev => prev.filter(n => n.id !== notificationId));
    setUnreadCount(prev => Math.max(0, prev - 1));
  } catch (err) {
    console.error('Error responding to follow request:', err);
  }
};

  const respondToJoinRequest = async (notificationId, action, groupId, requestId) => {
    try {
      if (!requestId) {
        console.error('Missing join request ID for notification', notificationId);
        return;
      }

      if ((action || '').toLowerCase() === 'accept') {
        await api.acceptJoinRequest(groupId, requestId);
      } else {
        await api.rejectJoinRequest(groupId, requestId);
      }

      setNotifications(prev => prev.filter(n => n.id !== notificationId));
      setUnreadCount(prev => Math.max(0, prev - 1));
    } catch (err) {
      console.error('Error responding to group join request:', err);
    }
  };

  useEffect(() => {
    const handleNotificationEvent = () => {
      // A live push means the backend just persisted a fresh notification —
      // refetch the authoritative list so items carry their real DB ids
      // (accept/reject calls need them).
      fetchNotifications();
    };

    window.addEventListener('notification', handleNotificationEvent);
    return () => window.removeEventListener('notification', handleNotificationEvent);
  }, []);

  return (
    <NotificationContext.Provider
      value={{
        notifications,
        unreadCount,
        fetchNotifications,
        addNotification,
        markNotificationAsRead,
        respondToFollow,
        respondToJoinRequest
      }}
    >
      {children}
    </NotificationContext.Provider>
  );
}

export const useNotifications = () => useContext(NotificationContext);
