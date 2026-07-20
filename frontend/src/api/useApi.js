import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  withCredentials: true,
});

// (Optional) Keep for other callers, but we won't use it to block requests here.
const hasToken = () => {
  return document.cookie.includes('token=');
};

export const get = async (url) => {
  try {
    const res = await api.get(url);
    return res.data;
  } catch (error) {
    if (error.response?.status === 401) {
      // Auth error: user not logged in
      return null;
    }
    throw error.response?.data || error;
  }
};

export const post = async (url, payload) => {
  try {
    const res = await api.post(url, payload);
    return res.data;
  } catch (error) {
    if (error.response?.status === 401) {
      throw new Error('No authentication token');
    }
    throw error.response?.data || error;
  }
};

export const put = async (url, payload) => {
  try {
    // ❌ removed the local cookie pre-check; let the server decide
    const res = await api.put(url, payload);
    return res.data;
  } catch (error) {
    if (error.response?.status === 401) {
      throw new Error('No authentication token');
    }
    throw error.response?.data || error;
  }
};

export const del = async (url) => {
  try {
    // ❌ removed the local cookie pre-check; let the server decide
    const res = await api.delete(url);
    return res.data;
  } catch (error) {
    if (error.response?.status === 401) {
      throw new Error('No authentication token');
    }
    throw error.response?.data || error;
  }
};
