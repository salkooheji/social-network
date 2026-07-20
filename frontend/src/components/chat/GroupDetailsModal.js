import React from 'react';
import UserAvatar from '../users/UserAvatar';
import './GroupDetailsModal.css';

const GroupDetailsModal = ({ isOpen, onClose, group, members }) => {
  if (!isOpen || !group) return null;

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="group-details-modal" onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h2>Group Details</h2>
          <button className="close-button" onClick={onClose}>×</button>
        </div>
        
        <div className="modal-content">
          <div className="group-info">
            <UserAvatar user={group} size={80} isGroup={true} />
            <div className="group-text">
              <h3 className="group-name">{group.name}</h3>
              {group.description && (
                <p className="group-description">{group.description}</p>
              )}
              <div className="group-meta">
                <span className="member-count">{members.length} members</span>
                <span className="created-date">
                  Created on {new Date(group.createdAt).toLocaleDateString()}
                </span>
              </div>
            </div>
          </div>
          
          <div className="members-section">
            <h4>Members</h4>
            <div className="members-list">
              {members.map(member => (
                <div key={member.id} className="member-item">
                  <UserAvatar user={member} size={40} />
                  <span className="member-name">
                    {member.firstName} {member.lastName}
                    {member.id === group.creatorId && (
                      <span className="creator-badge">Creator</span>
                    )}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default GroupDetailsModal;