import React from 'react';
import { Link } from 'react-router-dom';
import './CommentNotification.css';
const CommentNotification = ({ notification }) => {
  return (
    <div className="comment-notification">
      <div className="notification-content">
        <p>
          <strong>{notification.sender.firstName}</strong> commented on your post
        </p>
        {/* <div className="action-buttons">
          <Link 
            to={`/`}
            className="view-post-btn"
          >
            View Post
          </Link>
        </div> */}
      </div>
    </div>
  );
};

// Make sure to export as default
export default CommentNotification;