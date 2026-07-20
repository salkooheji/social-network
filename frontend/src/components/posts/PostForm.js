// PostForm.js
import React, { useState, useEffect } from 'react';
import { createPost } from '../../api/posts';
import { getMyGroups } from '../../api/groups';
import { getCloseFriendsList, updateCloseFriends } from '../../api/users';
import useWebSocket from '../../hooks/useWebSocket';
import { useAuth } from '../../context/AuthContext';
import './PostCard.css';

export default function PostForm({ onPostCreated, onOpenCloseFriendsModal }) {
  const [content, setContent] = useState('');
  const [image, setImage] = useState(null);
  const [privacy, setPrivacy] = useState('public');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [isGroupPost, setIsGroupPost] = useState(false);
  const [groups, setGroups] = useState([]);
  const [selectedGroupId, setSelectedGroupId] = useState(null);
  const [closeFriendsList, setCloseFriendsList] = useState([]);
  const [closeFriendsError, setCloseFriendsError] = useState('');

  const { sendMessage } = useWebSocket();
  const { user } = useAuth();

  useEffect(() => {
    loadCloseFriendsList();
  }, []);

  useEffect(() => {
    if (!isGroupPost) return;
    loadGroups();
  }, [isGroupPost]);

  const loadGroups = async () => {
    try {
      const data = await getMyGroups();
      setGroups(data || []);
      if (data?.length > 0 && selectedGroupId == null) {
        setSelectedGroupId(data[0].id);
      }
    } catch (err) {
      console.error('Failed to load groups:', err);
    }
  };

  const loadCloseFriendsList = async () => {
    try {
      const friends = await getCloseFriendsList();
      setCloseFriendsList(friends);
      setCloseFriendsError('');
    } catch (err) {
      console.error('Failed to load close friends:', err);
      setCloseFriendsError('Failed to load close friends list');
      setCloseFriendsList([]);
    }
  };

  const handleSubmit = async (e) => {
  e.preventDefault();
  if (!content.trim() && !image) {
    setError('Post cannot be empty');
    return;
  }

  if (isGroupPost && !selectedGroupId) {
    setError('Please select a group to post to');
    return;
  }

  // For close friends posts
  const isCloseFriendsPost = privacy === 'close_friends';
  
  // Validate close friends selection if this is a close friends post
  if (isCloseFriendsPost && closeFriendsList.length === 0) {
    setError('Please select at least one close friend');
    return;
  }

  setIsSubmitting(true);
  try {
    // Map close_friends to almost_private for backend compatibility
    const backendPrivacy = isCloseFriendsPost ? 'almost_private' : privacy;
    
    const postData = {
      content: content.trim(),
      privacy: backendPrivacy,
      image,
      isCloseFriends: isCloseFriendsPost // This should be true for close friends posts
    };

    // Add debug logging
    console.log('Creating post with data:', {
      content: content.trim(),
      privacy: backendPrivacy,
      isCloseFriends: isCloseFriendsPost,
      hasImage: !!image,
      isGroupPost,
      selectedGroupId,
      closeFriendsCount: closeFriendsList.length
    });

    // Add recipient IDs for close friends posts
    if (isCloseFriendsPost) {
      postData.recipientIDs = closeFriendsList;
    }

    if (isGroupPost) {
      postData.groupId = selectedGroupId;
    }

    const res = await createPost(postData);
    const createdPostRaw = res?.post ?? res;
    const createdPost = {
      ...createdPostRaw,
      user: createdPostRaw.user ?? {
        id: user?.id,
        firstName: user?.firstName,
        lastName: user?.lastName,
        avatar: user?.avatar,
        nickname: user?.nickname,
      },
    };

    // Reset form
    setContent('');
    setImage(null);
    setPrivacy('public');
    setIsGroupPost(false);
    setSelectedGroupId(null);
    setError('');

    onPostCreated?.(createdPost);

    try {
      sendMessage({
        type: 'new_post',
        payload: createdPost
      });
    } catch (wsErr) {
      console.warn('WebSocket send failed', wsErr);
    }
  } catch (err) {
    console.error('Failed to create post:', err);
    setError(err.response?.data?.error || err.message || 'Failed to create post');
  } finally {
    setIsSubmitting(false);
  }
};

  const handleImageChange = (e) => {
    const file = e.target.files[0];
    if (!file) return;

    if (file.size > 5 * 1024 * 1024) {
      setError('Image size should be less than 5MB');
      return;
    }

    const reader = new FileReader();
    reader.onloadend = () => {
      setImage(reader.result);
      setError('');
    };
    reader.onerror = () => {
      setError('Failed to read the image file');
    };
    reader.readAsDataURL(file);
  };

  const handleSaveCloseFriends = async (selectedFriends) => {
    try {
      await updateCloseFriends(selectedFriends);
      setCloseFriendsList(selectedFriends);
      setCloseFriendsError('');
    } catch (err) {
      console.error('Failed to update close friends:', err);
      setCloseFriendsError('Failed to update close friends list');
    }
  };

  const handleOpenCloseFriendsModal = () => {
    if (onOpenCloseFriendsModal) {
      onOpenCloseFriendsModal(handleSaveCloseFriends, closeFriendsList);
    }
  };

  return (
    <div className="post-card post-form-container">
      {error && <div className="error-message">{error}</div>}
      {closeFriendsError && <div className="error-message">{closeFriendsError}</div>}
      
      <form onSubmit={handleSubmit}>
        <div className="post-content">
          <textarea
            value={content}
            onChange={(e) => setContent(e.target.value)}
            placeholder="What's on your mind?"
            rows="3"
          />
        </div>

        {image && (
          <div className="image-preview">
            <img 
              src={image}
              alt="Preview" 
              className="post-image-preview"
            />
            <button 
              type="button" 
              onClick={() => setImage(null)}
              className="remove-image-btn"
            >
              ×
            </button>
          </div>
        )}

        <div className="post-actions">
          <div className="form-controls">
            <label className="image-upload-btn">
              <input 
                type="file" 
                accept="image/*" 
                onChange={handleImageChange}
                style={{ display: 'none' }}
              />
              📷 Photo
            </label>

            <select
              value={privacy}
              onChange={(e) => setPrivacy(e.target.value)}
              className="privacy-selector"
            >
              <option value="public">🌍 Public (Everyone)</option>
              <option value="almost_private">👥 Friends Only (Followers)</option>
              <option value="close_friends">⭐ Close Friends Only</option>
            </select>

            {privacy === 'close_friends' && (
              <div className="close-friends-section">
                <span className="close-friends-count">
                  {closeFriendsList.length} close friends selected
                </span>
                <button
                  type="button"
                  className="manage-close-friends-btn"
                  onClick={handleOpenCloseFriendsModal}
                >
                  Manage List
                </button>
              </div>
            )}

            <label style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <input
                type="checkbox"
                checked={isGroupPost}
                onChange={(e) => setIsGroupPost(e.target.checked)}
              />
              <span style={{ fontSize: 14 }}>Post to group</span>
            </label>

            {isGroupPost && (
              <select
                value={selectedGroupId ?? ''}
                onChange={(e) => setSelectedGroupId(e.target.value ? parseInt(e.target.value, 10) : null)}
                className="privacy-selector"
                style={{ minWidth: 160 }}
              >
                <option value="">Select group...</option>
                {groups.map(g => (
                  <option key={g.id} value={g.id}>{g.name}</option>
                ))}
              </select>
            )}
          </div>

          <button 
            type="submit" 
            disabled={isSubmitting || (!content.trim() && !image)}
            className="submit-btn"
          >
            {isSubmitting ? 'Posting...' : 'Post'}
          </button>
        </div>
      </form>
    </div>
  );
}