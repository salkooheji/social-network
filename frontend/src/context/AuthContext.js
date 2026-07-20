import React, { createContext, useContext, useState, useEffect, useRef } from 'react';
import * as authApi from '../api/auth';

const AuthContext = createContext();

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [isAuthenticated, setIsAuthenticated] = useState(false);

  
  // prevent duplicate network calls in React 18 StrictMode (dev)
  const fetchedRef = useRef(false);

  useEffect(() => {
    // Always check authentication status, even on auth pages
    // This ensures proper state reset after logout
    if (fetchedRef.current) return;
    fetchedRef.current = true;

    const loadUser = async () => {
      try {
        const userData = await authApi.getMe(); // return null on 401
        setUser(userData);
        setIsAuthenticated(!!userData);
      } catch (error) {
        setUser(null);
        setIsAuthenticated(false);
      } finally {
        setLoading(false);
      }
    };

    loadUser();
  }, []); // Remove isAuthPage dependency

  // Safer merge if user is still null
  const updateUser = (updatedData) => {
    setUser((prev) => ({ ...(prev || {}), ...updatedData }));
  };

  const login = async (credentials) => {
    try {
      const userData = await authApi.login(credentials);
      // The login response may be slim — always refresh the full profile
      const fullUser = await authApi.getMe().catch(() => null);
      const finalUser = fullUser || userData;
      setUser(finalUser);
      setIsAuthenticated(true);
      return finalUser;
    } catch (error) {
      console.error('Login context error:', error);
      throw error;
    }
  };

  const register = async (userData) => {
    try {
      const data = await authApi.register(userData);
      return data;
    } catch (error) {
      console.error('Register context error:', error);
      throw error;
    }
  };

  const logout = async () => {
    try {
      await authApi.logout();
      setUser(null);
      setIsAuthenticated(false);
    } catch (error) {
      console.error('Logout error:', error);
      throw error;
    }
  };

  // Add a function to clear auth state
  const clearAuthState = () => {
    setUser(null);
    setIsAuthenticated(false);
  };

  return (
    <AuthContext.Provider value={{
      user,
      isAuthenticated,
      login,
      register,
      logout,
      loading,
      updateUser,
      clearAuthState // Add this function
    }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error('useAuth must be used within an AuthProvider');
  return context;
}