import React, { useState, useEffect } from 'react';
import { getAllUsers, getOnlineUsers } from '../../api/users';
import UserAvatar from '../users/UserAvatar';
import './UserSelectionModal.css';

const UserSelectionModal = ({ isOpen, onClose, onSelectUser, currentUserId }) => {
  const [users, setUsers] = useState([]);
  const [filteredUsers, setFilteredUsers] = useState([]);
  const [onlineUsers, setOnlineUsers] = useState(new Set());
  const [searchTerm, setSearchTerm] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Fetch users on modal open
  // Fetch users on modal open
useEffect(() => {
  if (!isOpen) return;
  
  const fetchData = async () => {
    setLoading(true);
    try {
      // Fetch all users
      const userData = await getAllUsers();
      
      // Fetch online users
      const onlineData = await getOnlineUsers();
      
      // Ensure we have arrays even if API returns null
      const usersArray = Array.isArray(userData) ? userData : [];
      const onlineUsersList = Array.isArray(onlineData?.onlineUsers) ? onlineData.onlineUsers : [];
      
      setOnlineUsers(new Set(onlineUsersList));
      
      // Filter out current user and add online status
      const filtered = usersArray
        .filter(user => user.id !== currentUserId)
        .map(user => ({
          ...user,
          isOnline: onlineUsersList.includes(user.id)
        }));
        
      setUsers(filtered);
      setFilteredUsers(filtered);
    } catch (err) {
      setError('Failed to load users. Please try again.');
      console.error('Error fetching users:', err);
    } finally {
      setLoading(false);
    }
  };
  
  fetchData();
}, [isOpen, currentUserId]);

  // Filter users based on search term
  useEffect(() => {
    if (searchTerm === '') {
      setFilteredUsers(users);
    } else {
      const filtered = users.filter(user => 
        `${user.firstName} ${user.lastName}`.toLowerCase().includes(searchTerm.toLowerCase())
      );
      setFilteredUsers(filtered);
    }
  }, [searchTerm, users]);

  const handleUserSelect = (user) => {
    onSelectUser(user);
    onClose();
  };

  if (!isOpen) return null;

  return (
    <div className="modal-backdrop">
      <div className="user-selection-modal">
        <div className="modal-header">
          <h2>Start New Chat</h2>
          <button className="close-button" onClick={onClose}>
            &times;
          </button>
        </div>
        
        <div className="modal-body">
          {error && <div className="error-message">{error}</div>}
          
          <div className="form-group">
            <label>Search Users</label>
            <input
              type="text"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              placeholder="Search users..."
              className="search-input"
              autoFocus
            />
          </div>
          
          <div className="users-list">
            {loading ? (
              <div className="loading">Loading users...</div>
            ) : filteredUsers.length === 0 ? (
              <div className="no-users">No users found</div>
            ) : (
              filteredUsers.map(user => (
                <div 
                  key={user.id} 
                  className="user-item"
                  onClick={() => handleUserSelect(user)}
                >
                  <div className="user-info">
                    <UserAvatar user={user} size={40} />
                    <div className="user-details">
                      <div className="user-name">
                        {user.firstName} {user.lastName}
                      </div>
                      {user.isOnline && (
                        <div className="online-status">Online</div>
                      )}
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
        
        <div className="modal-footer">
          <button className="cancel-button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
};

export default UserSelectionModal;