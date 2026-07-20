import * as api from './useApi';

export const createGroup = (groupData) => api.post('/api/groups', groupData);
export const getMyGroups = () => api.get('/api/groups');
export const getGroupConversations = () => api.get('/api/groups/conversations');
export const getGroupDetail = (groupId) => api.get(`/api/groups/${groupId}`);
export const getGroupMembers = (groupId) => api.get(`/api/groups/${groupId}/members`);
export const getGroupMessages = (groupId) => api.get(`/api/groups/${groupId}/messages`);
export const getGroupEvents = (groupId) => api.get(`/api/groups/${groupId}/events`);
export const createGroupEvent = (groupId, eventData) => api.post(`/api/groups/${groupId}/events`, eventData);
export const respondToGroupEvent = (groupId, eventId, going) =>
  api.post(`/api/groups/${groupId}/events/respond`, {
    eventId,
    response: going ? 'going' : 'not_going',
  });
export const getGroupEvent = (groupId, eventId) => api.get(`/api/groups/${groupId}/events/${eventId}`);
export const updateGroupMembers = (groupId, payload) => api.post(`/api/groups/${groupId}/members`, payload);
export const inviteToGroup = (groupId, userId) => api.post(`/api/groups/${groupId}/invite`, { userId });
export const requestToJoinGroup = (groupId) => api.post(`/api/groups/${groupId}/request`);
export const acceptGroupInvite = (inviteId) =>
  api.post('/api/groups/invites', { inviteId, accept: true });

export const declineGroupInvite = (inviteId) =>
  api.post('/api/groups/invites', { inviteId, accept: false });

export const getGroupInvites = () => api.get('/api/groups/invites');
export const getGroupRequests = (groupId) => api.get(`/api/groups/${groupId}/requests`);
export const acceptJoinRequest = (groupId, requestId) => {
  return api.post(`api/groups/${groupId}/respond-request`, {
    requestId: requestId,
    approve: true  // Change from 'accept' to true
  });
};

export const rejectJoinRequest = (groupId, requestId) => {
  return api.post(`api/groups/${groupId}/respond-request`, {
    requestId: requestId,
    approve: false  // Change from 'reject' to false
  });
};
export const getPublicGroups = () => api.get('/api/groups/public');
export const browsePublicGroups = () => api.get('/api/groups/browse');
export const joinPublicGroup = (groupId) => api.post('/api/groups/browse', { groupId });
export const leaveGroup = (groupId) => api.del(`/api/groups/${groupId}/leave`);