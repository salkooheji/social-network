// api/users.js
import * as api from './useApi';

// Helpers to normalize shapes
const unwrap = (res) => (res && res.data !== undefined ? res.data : res);
const asArray = (v) =>
  Array.isArray(v) ? v : (v?.posts ?? v?.items ?? v?.results ?? v?.rows ?? []);

// ---- User-related ----
export const getUser = async (userId) => {
  const raw = unwrap(await api.get(`/api/user/${userId}`));
  return raw ?? null;
};

export const updateProfile = (profileData) =>
  api.put('/api/user/profile', profileData);

export const followUser = (userId) =>
  api.post(`/api/user/${userId}/follow`);

export const unfollowUser = (userId) =>
  api.post(`/api/user/${userId}/unfollow`);

export const getFollowing = async (userId) => {
  const raw = unwrap(await api.get(`/api/user/${userId}/following`));
  return asArray(raw) || asArray(raw?.following);
};

export const getFollowers = async (userId) => {
  const raw = unwrap(await api.get(`/api/user/${userId}/followers`));
  return asArray(raw) || asArray(raw?.followers);
};

export const getAllUsers = async () => {
  const raw = unwrap(await api.get('/api/user/all'));
  return asArray(raw);
};

export const checkFollowStatus = async (userId) => {
  const raw = unwrap(await api.get(`/api/user/${userId}/follow-status`));
  return typeof raw === 'string' ? raw : (raw?.status ?? 'not_following');
};

// ---- Post-related ----
export const getUserPosts = async (userId) => {
  const res = await api.get(`/api/user/${userId}/posts`);
  console.log('[API] getUserPosts raw:', res);
  const raw = unwrap(res);
  const posts = Array.isArray(raw) ? raw : (raw?.posts ?? asArray(raw));
  return posts;
};

export const getFeed = async () => {
  const raw = unwrap(await api.get('/api/posts'));
  return Array.isArray(raw) ? raw : (raw?.posts ?? asArray(raw));
};

export const createPost = (postData) =>
  api.post('/api/posts', postData);

// Update the addComment function to support images
// Update addComment to match post creation (JSON with base64)
export const addComment = (postId, commentText, image = null) => {
  return api.post(`/api/posts/${postId}/comments`, { 
    content: commentText,
    image: image  // base64 string, same as posts
  });
};
// Update getComments to handle the new image field
export const getComments = async (postId) => {
  const raw = unwrap(await api.get(`/api/posts/${postId}/comments`));
  return Array.isArray(raw) ? raw : (raw?.comments ?? asArray(raw));
};

export const getCloseFriendsFeed = async () => {
  const raw = unwrap(await api.get('/api/posts/close-friends'));
  return Array.isArray(raw) ? raw : (raw?.posts ?? asArray(raw));
};