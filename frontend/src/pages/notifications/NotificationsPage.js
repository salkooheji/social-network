  import React, { useEffect } from 'react';
  import { useNotifications } from '../../context/NotificationContext';
  import NotificationItem from '../../components/notifications/NotificationItem';
  import './NotificationsPage.css';

  const NotificationsPage = () => {
    const { notifications, fetchNotifications, respondToFollow } = useNotifications();
    
    useEffect(() => {
      fetchNotifications();
    }, [fetchNotifications]);
    
    const handleAction = (notificationId, action) => {
      console.log('Handling action:', action, 'for notification:', notificationId);
      
      // For follow requests
      if (action === 'accept' || action === 'reject') {
        respondToFollow(notificationId, action)
          .then(() => fetchNotifications()) // Refresh notifications after action
          .catch(error => console.error('Follow action failed:', error));
      }
      // For group join requests (you might need to add this later)
      else if (action === 'approve' || action === 'reject') {
        // You'll need to implement this if you have group join requests
        console.log('Group join request action:', action, notificationId);
      }
    };

    return (
      <div className="notifications-page">
        <div className="page-header">
          <h1>Notifications</h1>
          <button 
            className="refresh-button" 
            onClick={fetchNotifications}
            title="Refresh notifications"
          >
            ↻
          </button>
        </div>
        
        <div className="notifications-list">
          {notifications.length === 0 ? (
            <div className="empty-state">No notifications yet</div>
          ) : (
            notifications.map(notification => (
              <NotificationItem 
                key={notification.id} 
                notification={notification}
                onFollowAction={handleAction} 
              />
            ))
          )}
        </div>
      </div>
    );
  };

  export default NotificationsPage;