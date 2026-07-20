import React from 'react';
import './UserAvatar.css';

const UserAvatar = ({ user, size = 40, className = '', isGroup = false }) => {
  // Handle missing avatars
  const defaultAvatar = isGroup ? '/group-avatar.png' : '/default-avatar.png';
  const avatarUrl = user?.avatar || defaultAvatar;
  
  return (
    <div className={`user-avatar-container ${className}`} style={{ width: size, height: size }}>
      <img 
        src={avatarUrl} 
        alt={isGroup ? 'Group Avatar' : `${user?.firstName} ${user?.lastName}`} 
        className="user-avatar"
        onError={(e) => {
          // Fall back exactly once — never retry, even if the fallback
          // itself fails (a retry loop here once flooded the dev server).
          if (e.target.dataset.fallbackApplied) return;
          e.target.dataset.fallbackApplied = '1';
          e.target.src = defaultAvatar;
        }}
      />
      {isGroup && (
         <div className="group-avatar-overlay" style={{ width: size, height: size }}>
          <svg 
            xmlns="http://www.w3.org/2000/svg" 
            viewBox="0 0 24 24" 
            fill="white"
            style={{ width: size * 0.5, height: size * 0.5 }}
          >
            <path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/>
          </svg>
        </div>
      )}
    </div>
  );
};

export default UserAvatar;