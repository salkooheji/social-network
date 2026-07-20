import axios from 'axios';

const API_URL = 'http://localhost:8080/api/user';

const api = axios.create({
  baseURL: API_URL,
  withCredentials: true
});

const unwrap = (res) => (res && res.data !== undefined ? res.data : res);
const asArray = (v) => Array.isArray(v) ? v : (v?.posts ?? v?.items ?? v?.results ?? v?.rows ?? []);


export const getOnlineUsers = async () => (await api.get('/online')).data;
export const checkUserOnlineStatus = async (userId) => (await api.get(`/online/check?userId=${userId}`)).data;

export const getUserPosts = async (userId) => {
  const response = await api.get(`/${userId}/posts`);
  console.log(response.data);
  return response;
};

export const getUser = async (userId) => {
  try {
    const response = await api.get(`/${userId}`);
    console.log("this is the response", response.data);
    return response.data;
  } catch (error) {
    throw error.response?.data?.message || 'Failed to fetch user';
  }
};

export const updateProfile = async (profileData) => {
  try {
    const payload = { ...profileData };
    if (!payload.avatar) delete payload.avatar;

    const response = await api.put('/profile', payload);
    return response.data;
  } catch (error) {
    throw error.response?.data?.message || 'Failed to update profile';
  }
};


export const followUser = async (userId) => {
  try {
    await api.post(`/${userId}/follow`);
  } catch (error) {
    throw error.response?.data?.message || 'Failed to follow user';
  }
};

export const unfollowUser = async (userId) => {
  try {
    await api.post(`/${userId}/unfollow`);
  } catch (error) {
    throw error.response?.data?.message || 'Failed to unfollow user';
  }
};

export const getFollowing = async (userId) => {
  try {
    const response = await api.get(`/${userId}/following`);
    return response.data;
  } catch (error) {
    throw error.response?.data?.message || 'Failed to fetch following list';
  }
};

export const getFollowers = async (userId) => {
  try {
    const response = await api.get(`/${userId}/followers`);
    return response.data;
  } catch (error) {
    throw error.response?.data?.message || 'Failed to fetch followers list';
  }
};
export const getAllUsers = async () => {
  try {
    const response = await api.get('/all');
    return response.data;
  } catch (error) {
    throw error.response?.data?.message || 'Failed to fetch users';
  }
};
export const checkFollowStatus = async (userId) => {
  try {
    // Add leading slash to ensure correct URL formation
    const response = await api.get(`/${userId}/follow-status`);
    return response.data.status;
  } catch (error) {
    console.error('Error details:', {
      config: error.config,
      response: error.response
    });
    throw error;
  }
};
export const getCloseFriendsList = async () => {
  try {
    const response = await api.get('/close-friends');
    const raw = unwrap(response);
    return Array.isArray(raw) ? raw : [];
  } catch (error) {
    console.error('Error in getCloseFriendsList:', error);
    return [];
  }
};

// Update your updateCloseFriends function
export const updateCloseFriends = async (closeFriends) => {
  try {
    const response = await api.put('/close-friends', { closeFriends });
    return unwrap(response);
  } catch (error) {
    console.error('Error in updateCloseFriends:', error);
    throw error;
  }
};