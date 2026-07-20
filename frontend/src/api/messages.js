import * as api from './useApi';

export const getConversations = () => api.get('/api/messages/conversations');
export const getPrivateMessages = (receiverId) => api.get(`/api/messages/private/${receiverId}`);
export const sendMessage = (receiverId, content) => api.post('/api/messages', { receiverId, content });
