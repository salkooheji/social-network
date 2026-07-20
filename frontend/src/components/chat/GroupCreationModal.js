import React, { useState, useEffect } from 'react';
import { getAllUsers } from '../../api/users';
import UserAvatar from '../users/UserAvatar';
import './GroupCreationModal.css';

const GroupCreationModal = ({ isOpen, onClose, onCreateGroup, currentUserId, nameMax, descMax }) => {
  const [users, setUsers] = useState([]);
  const [filteredUsers, setFilteredUsers] = useState([]);
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedUsers, setSelectedUsers] = useState([]);
  const [groupName, setGroupName] = useState('');
  const [groupDescription, setGroupDescription] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [isPublic, setIsPublic] = useState(false);
  const [isCreating, setIsCreating] = useState(false);
  const [nameCharCount, setNameCharCount] = useState(0);
  const [descCharCount, setDescCharCount] = useState(0);

  // Reset form when modal opens or closes
  useEffect(() => {
    if (isOpen) {
      // Fetch users when modal opens
      const fetchUsers = async () => {
        setLoading(true);
        try {
          const data = await getAllUsers();
          const filtered = data.filter(user => user.id !== currentUserId);
          setUsers(filtered);
          setFilteredUsers(filtered);
        } catch (err) {
          setError('Failed to load users. Please try again.');
          console.error('Error fetching users:', err);
        } finally {
          setLoading(false);
        }
      };
      
      fetchUsers();
    } else {
      // Reset form when modal closes
      setGroupName('');
      setGroupDescription('');
      setSelectedUsers([]);
      setSearchTerm('');
      setError('');
      setIsPublic(false);
      setIsCreating(false);
      setNameCharCount(0);
      setDescCharCount(0);
    }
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

  // Handle group name input with character limit
  const handleNameChange = (e) => {
    const value = e.target.value;
    if (value.length <= nameMax) {
      setGroupName(value);
      setNameCharCount(value.length);
    }
  };

  // Handle group description input with character limit
  const handleDescriptionChange = (e) => {
    const value = e.target.value;
    if (value.length <= descMax) {
      setGroupDescription(value);
      setDescCharCount(value.length);
    }
  };

  const handleUserSelect = (userId) => {
    setSelectedUsers(prev => {
      if (prev.includes(userId)) {
        return prev.filter(id => id !== userId);
      } else {
        return [...prev, userId];
      }
    });
  };

  const handleSubmit = async () => {
    if (!groupName.trim()) {
      setError('Group name is required');
      return;
    }
    
    if (groupName.length > nameMax) {
      setError(`Group name must be at most ${nameMax} characters.`);
      return;
    }
    
    if (groupDescription.length > descMax) {
      setError(`Group description must be at most ${descMax} characters.`);
      return;
    }
    
    setIsCreating(true);
    setError('');
    
    try {
      await onCreateGroup({
        name: groupName.trim(),
        description: groupDescription.trim(),
        invitedUserIds: selectedUsers,
        isPublic: isPublic
      });
    } catch (err) {
      setError('Failed to create group. Please try again.');
      setIsCreating(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="modal-backdrop">
      <div className="group-creation-modal">
        <div className="modal-header">
          <h2>Create New Group</h2>
          <button className="close-button" onClick={onClose} disabled={isCreating}>
            &times;
          </button>
        </div>
        
        <div className="modal-body">
          {error && <div className="error-message">{error}</div>}
          
          {isCreating && (
            <div className="success-message">
              Group creating, please wait!
            </div>
          )}
          
          <div className="form-group">
            <label htmlFor="groupName">
              Group Name: {nameCharCount}/{nameMax} characters
            </label>
            <input
              type="text"
              id="groupName"
              value={groupName}
              onChange={handleNameChange}
              placeholder="Enter group name"
              disabled={isCreating}
              maxLength={nameMax}
            />
            <div className="char-counter">
              {nameCharCount}/{nameMax}
            </div>
          </div>
          
          <div className="form-group">
            <label htmlFor="groupDescription">
              Description: {descCharCount}/{descMax} characters
            </label>
            <textarea
              id="groupDescription"
              value={groupDescription}
              onChange={handleDescriptionChange}
              placeholder="Enter group description"
              disabled={isCreating}
              rows={3}
              maxLength={descMax}
            />
            <div className="char-counter">
              {descCharCount}/{descMax}
            </div>
          </div>
          
          <div className="form-group">
            <label className="switch-label">Group Privacy</label>
            <div className="toggle-switch">
              <label className="switch">
                <input
                  type="checkbox"
                  checked={isPublic}
                  onChange={(e) => setIsPublic(e.target.checked)}
                  disabled={isCreating}
                />
                <span className="slider"></span>
              </label>
              <span>{isPublic ? "Public" : "Private"}</span>
            </div>
          </div>
          
          <div className="form-group">
            <label>Invite Members (Optional)</label>
            <input
              type="text"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              placeholder="Search users to invite..."
              className="search-input"
              disabled={isCreating}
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
                  className={`user-item ${selectedUsers.includes(user.id) ? 'selected' : ''}`}
                  onClick={() => !isCreating && handleUserSelect(user.id)}
                >
                  <div className="user-info">
                    <UserAvatar user={user} size={40} />
                    <div className="user-name">
                      {user.firstName} {user.lastName}
                    </div>
                  </div>
                  <div className="checkbox-container">
                    <input
                      type="checkbox"
                      checked={selectedUsers.includes(user.id)}
                      onChange={() => handleUserSelect(user.id)}
                      onClick={(e) => e.stopPropagation()}
                      disabled={isCreating}
                    />
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
        
        <div className="modal-footer">
          <button className="cancel-button" onClick={onClose} disabled={isCreating}>
            Cancel
          </button>
          <button 
            className="create-button" 
            onClick={handleSubmit}
            disabled={isCreating || !groupName.trim()}
          >
            {isCreating ? 'Creating...' : 'Create Group'}
          </button>
        </div>
      </div>
    </div>
  );
};

export default GroupCreationModal;