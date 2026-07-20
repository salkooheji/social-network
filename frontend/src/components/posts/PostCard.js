// backend/src/components/posts/PostCard.js
import React from 'react';
import { useNavigate } from 'react-router-dom';
import './PostCard.css';
import { useAuth } from '../../context/AuthContext';
import * as postsApi from '../../api/posts';

function PostCard({ post, onCommentAdded, groupName }) {
  const navigate = useNavigate();
  const { user } = useAuth();
  const [comment, setComment] = React.useState('');
  const [commentImage, setCommentImage] = React.useState(null);
  const [comments, setComments] = React.useState([]);
  const [showComments, setShowComments] = React.useState(false);
  const [isSubmitting, setIsSubmitting] = React.useState(false);

  const handleProfileClick = () => {
    if (post?.user?.id) {
      navigate(`/profile/${post.user.id}`);
    }
  };

  React.useEffect(() => {
    const fetchComments = async () => {
      try {
        if (post?.id) {
          const data = await postsApi.getComments(post.id);
          setComments(data || []);
        }
      } catch (error) {
        console.error('Error fetching comments:', error);
        setComments([]);
      }
    };
    fetchComments();
  }, [post?.id]);

  // In PostCard.js - update the handleCommentImageChange function:
  const handleCommentImageChange = (e) => {
    const file = e.target.files[0];
    if (!file) return;

    if (file.size > 5 * 1024 * 1024) {
      alert('Image size should be less than 5MB');
      return;
    }

    const reader = new FileReader();
    reader.onloadend = () => {
      // This will create a base64 string like "data:image/jpeg;base64,/9j/4AAQSkZJRg..."
      setCommentImage(reader.result);
    };
    reader.onerror = () => {
      alert('Failed to read the image file');
    };
    reader.readAsDataURL(file); // This creates the base64 data URL
  };

  const handleRemoveCommentImage = () => {
    setCommentImage(null);
  };

  // In your handleAddComment function in PostCard.js
const handleAddComment = async () => {
  if ((!comment.trim() && !commentImage) || !post?.id) return;
  
  setIsSubmitting(true);
  try {
    const newComment = await postsApi.addComment(post.id, comment, commentImage);
    setComments(prev => [...prev, newComment]);
    setComment('');
    setCommentImage(null);
    if (onCommentAdded) onCommentAdded();
  } catch (error) {
    console.error('Error adding comment:', error);
    alert('Failed to add comment');
  } finally {
    setIsSubmitting(false);
  }
};

  if (!post) return <div className="post-card">Post not available</div>;

  if (post.privacy === 'private' && !post.can_view && post.user?.id !== user?.id) {
    return null;
  }

  const postUser = post.user || {};
  const postUserAvatar = postUser.avatar || '/default-avatar.png';
  const postUserName = `${postUser.firstName || 'Unknown'} ${postUser.lastName || 'User'}`;

  return (
    <div className="post-card">
      {/* Group badge */}
      {(post.groupId || post.group_id) && (groupName || post.groupName) && (
          <div className="group-badge">
            <strong>Group</strong>: {groupName ?? post.groupName}
          </div>
      )}

      <div 
        className="post-header" 
        onClick={handleProfileClick}
        style={{ cursor: 'pointer' }}
        
      >
        <img 
          src={postUserAvatar}
          alt={`${postUserName}'s avatar`}
          className="post-avatar"
          onError={(e) => e.target.src = '/default-avatar.png'}
        />
        <div className="post-user-info">
          <h4>{postUserName}</h4>
          <small>
            {post.created_at ? new Date(post.created_at).toLocaleString() : ''}
          </small>
        </div>
      </div>
      
      <div className="post-content">
        <p>{post.content || 'No content available'}</p>
        {post.image && (
          <img 
            src={post.image}
            alt="Post content"
            className="post-image"
            onError={(e) => e.target.style.display = 'none'}
          />
        )}
      </div>
      
      <div className="post-actions">
        <button onClick={() => setShowComments(!showComments)}>
          💬 {showComments ? 'Hide Comments' : `Comments (${comments.length})`}
        </button>
      </div>
      
      {showComments && (
        <div className="post-comments">
          {comments.map((comment) => {
              // Try different possible user data structures
              const commentUser = comment.user || {};
              const commentUserAvatar = commentUser.avatar || commentUser.Avatar || '/default-avatar.png';
              const commentUserName = commentUser.first_name && commentUser.last_name 
                  ? `${commentUser.first_name} ${commentUser.last_name}`
                  : commentUser.FirstName && commentUser.LastName
                  ? `${commentUser.FirstName} ${commentUser.LastName}`
                  : 'Unknown User';

              return (
                  <div key={comment.id} className="comment">
                      <img 
                          src={commentUserAvatar}
                          alt={`${commentUserName}'s avatar`}
                          className="comment-avatar"
                          onError={(e) => e.target.src = '/default-avatar.png'}
                      />
                      <div className="comment-content">
                          <strong>{commentUserName}</strong>
                          <p>{comment.content}</p>
                          {comment.image && comment.image !== "" && (
                              <div className="comment-image-container">
                                  <img 
                                      src={comment.image}
                                      alt="Comment attachment"
                                      className="comment-image"
                                      onError={(e) => e.target.style.display = 'none'}
                                  />
                              </div>
                          )}
                          <small>
                              {/* Fix: Use CreatedAt instead of createdAt */}
                              {comment.created_at ? new Date(comment.created_at).toLocaleString() : ''}
                          </small>
                      </div>
                  </div>
              );
          })}
          
          {user && (
            <div className="add-comment-container">
              <div className="add-comment">
                <textarea
                  value={comment}
                  onChange={(e) => setComment(e.target.value)}
                  placeholder="Add a comment..."
                  maxLength={500}
                  rows={2}
                />
                
                {commentImage && (
                  <div className="comment-image-preview">
                    <img 
                      src={commentImage}
                      alt="Preview" 
                      className="comment-image-preview-img"
                    />
                    <button 
                      type="button" 
                      onClick={handleRemoveCommentImage}
                      className="remove-comment-image-btn"
                    >
                      ×
                    </button>
                  </div>
                )}
                
                <div className="comment-actions">
                  <label className="comment-image-upload-btn">
                    <input 
                      type="file" 
                      accept="image/*" 
                      onChange={handleCommentImageChange}
                      style={{ display: 'none' }}
                    />
                    📷
                  </label>
                  <button 
                    onClick={handleAddComment} 
                    disabled={isSubmitting || (!comment.trim() && !commentImage)}
                    className="comment-submit-btn"
                  >
                    {isSubmitting ? 'Posting...' : 'Post'}
                  </button>
                </div>
              </div>
              <div
                className={`comment-char-counter ${
                  comment.length > 450 ? 'warning' : ''
                }`}
              >
                {comment.length} / 500
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export default PostCard;