import * as api from './useApi';

export const getNotifications = () => api.get('/api/notifications');
export const markAsRead = (notificationId) => api.put(`/api/notifications/${notificationId}/read`, {});
export const respondToFollow = (notificationId, action) =>
  api.post(`/api/notifications/${notificationId}/follow`, { action });
export const getUnreadCount = () => api.get('/api/notifications/unread-count');
export const createNotification = (notificationData) => api.post('/api/notifications', notificationData);
