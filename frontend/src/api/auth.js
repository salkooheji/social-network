import axios from 'axios';

const API_URL = 'http://localhost:8080/auth';

const api = axios.create({
  baseURL: API_URL,
  withCredentials: true
});
export const login = async (credentials) => {
  try {
    const payload = {
      email:
        typeof credentials.email === 'string'
          ? credentials.email.trim()
          : credentials.email?.email, // if you ever pass an object
      password: credentials.password,
    };

    const response = await api.post('/login', payload);
    return response.data.user;
  } catch (err) {
    const res = err.response;
    let message = 'Login failed';

    if (res) {
      const data = res.data;
      if (typeof data === 'string') {
        // backend returned plain text
        message = data || message;
      } else if (data && typeof data === 'object') {
        // common error keys
        message = data.error || data.message || data.detail || message;
      }
      // friendly default for auth errors if server is generic
      if (res.status === 401 && (!message || message === 'Login failed')) {
        message = 'Incorrect email or password';
      }
    }

    const error = new Error(message);
    error.status = res?.status;
    throw error;
  }
};
// api/auth.js
export const register = async (userData) => {
  try {
    const response = await api.post('/register', userData);
    return response.data;
  } catch (err) {
    const res = err.response;
    let message = 'Registration failed';

    if (res) {
      const d = res.data;
      if (typeof d === 'string') {
        message = d || message;
      } else if (d && typeof d === 'object') {
        message = d.error || d.message || d.detail || message;
      }

      // Friendly default for duplicate account cases
      if (res.status === 409 && (!message || message === 'Registration failed')) {
        message = 'Email already in use';
      }
    }

    const e = new Error(message);
    e.status = res?.status;
    throw e;
  }
};


export const logout = async () => {
  try {
    await api.post('/logout');
    setTimeout(() => window.location.reload(), 100);
  } catch (error) {
    console.error('Logout failed:', error);
  }
};

export const getMe = async () => {
  try {
    const response = await api.get('/me');
    return response.data;
  } catch (error) {
    if (error.response?.status === 401) {
      return null;
    }
    throw error;
  }
};

export const getCurrentUserId = async () => {
  try {
    const user = await getMe();
    return user.id;
  } catch (error) {
    throw new Error('Failed to fetch current user ID: ' + error.message);
  }
};