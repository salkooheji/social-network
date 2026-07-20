// components/closefriends/CloseFriendsModal.js
import React, { useState, useEffect } from 'react';
import { getFollowers } from '../../api/users';
import { useAuth } from '../../context/AuthContext';
import './CloseFriendsModal.css';

const CloseFriendsModal = ({ isOpen, onClose, onSave, currentCloseFriends = [] }) => {
  const [followers, setFollowers] = useState([]);
  const [selectedFriends, setSelectedFriends] = useState(new Set(currentCloseFriends));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const { user } = useAuth();

  useEffect(() => {
    if (isOpen && user) {
      loadFollowers();
      setSelectedFriends(new Set(currentCloseFriends));
    }
  }, [isOpen, currentCloseFriends, user]);

  const loadFollowers = async () => {
    try {
      setLoading(true);
      setError('');
      const followerList = await getFollowers(user.id);
      setFollowers(Array.isArray(followerList) ? followerList : []);
    } catch (err) {
      setError('Failed to load followers');
      console.error('Error loading followers:', err);
    } finally {
      setLoading(false);
    }
  };

  const toggleFriendSelection = (friendId) => {
    const newSelection = new Set(selectedFriends);
    if (newSelection.has(friendId)) {
      newSelection.delete(friendId);
    } else {
      newSelection.add(friendId);
    }
    setSelectedFriends(newSelection);
  };

  const handleSave = () => {
    onSave(Array.from(selectedFriends));
    onClose();
  };

  if (!isOpen) return null;

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="close-friends-modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h2>Manage Close Friends</h2>
          <button className="close-button" onClick={onClose}>&times;</button>
        </div>
        
        <div className="modal-body">
          <p className="modal-description">
            Select friends who will see your "Close Friends Only" posts
          </p>
          
          {error && <div className="error-message">{error}</div>}
          
          {loading ? (
            <div className="loading">Loading followers...</div>
          ) : followers.length === 0 ? (
            <div className="no-users">You don't have any followers yet</div>
          ) : (
            <div className="users-list">
              {followers.map(follower => (
                <div key={follower.id} className="user-item">
                  <label className="friend-selector">
                    <input
                      type="checkbox"
                      checked={selectedFriends.has(follower.id)}
                      onChange={() => toggleFriendSelection(follower.id)}
                    />
                    <div className="user-info-container">
                      <img 
                        src={follower.avatar || '/default-avatar.png'} 
                        alt={follower.username || 'User'}
                        className="user-avatar"
                      />
                      <div className="user-info">
                        <div className="user-name">
                          {follower.firstName} {follower.lastName}
                        </div>
                        <div className="user-username">
                          @{follower.username || 'user'}
                        </div>
                      </div>
                    </div>
                  </label>
                </div>
              ))}
            </div>
          )}
        </div>
        
        <div className="modal-actions">
          <button className="cancel-btn" onClick={onClose}>Cancel</button>
          <button 
            className="save-btn" 
            onClick={handleSave}
            disabled={loading}
          >
            Save Changes
          </button>
        </div>
      </div>
    </div>
  );
};

export default CloseFriendsModal;