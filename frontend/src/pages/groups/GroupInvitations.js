import React, { useState, useEffect } from 'react';
import { getGroupInvites, acceptGroupInvite, declineGroupInvite } from '../../api/groups';
import { useAuth } from '../../context/AuthContext';
import './GroupInvitations.css';

const GroupInvitations = () => {
  const [invitations, setInvitations] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [responding, setResponding] = useState({}); // Track which invitations are being processed
  const { user } = useAuth();

  useEffect(() => {
    fetchInvitations();
  }, []);

  const fetchInvitations = async () => {
    try {
      const data = await getGroupInvites();
      setInvitations(data || []);
    } catch (err) {
      setError('Failed to load invitations');
      console.error('Error fetching invitations:', err);
      setInvitations([]);
    } finally {
      setLoading(false);
    }
  };

  const handleRespond = async (inviteId, accept) => {
    try {
      // Set responding state for this invitation
      setResponding(prev => ({ ...prev, [inviteId]: true }));
      
      if (accept) {
        await acceptGroupInvite(inviteId);
      } else {
        await declineGroupInvite(inviteId);
      }
      
      // Remove the responded invitation from the list
      setInvitations(prev => prev ? prev.filter(inv => inv.id !== inviteId) : []);
      setError('');
    } catch (err) {
      setError('Failed to respond to invitation');
      console.error('Error responding to invitation:', err);
    } finally {
      // Clear responding state
      setResponding(prev => ({ ...prev, [inviteId]: false }));
    }
  };

  if (loading) return <div className="loading">Loading invitations...</div>;

  return (
    <div className="group-invitations-page">
      <h2>Group Invitations</h2>
      
      {error && <div className="error-message">{error}</div>}
      
      {invitations && invitations.length === 0 ? (
        <div className="no-invitations">
          <p>You have no pending group invitations.</p>
        </div>
      ) : (
        <div className="invitations-list">
          {invitations && invitations.map(invitation => (
            <div key={invitation.id} className="invitation-card">
              <div className="invitation-info">
                <h3>{invitation.group.name}</h3>
                <p>
                  Invited by: {invitation.inviter.firstName} {invitation.inviter.lastName}
                </p>
                <p className="invitation-date">
                  Sent on: {new Date(invitation.createdAt).toLocaleDateString()}
                </p>
                
                {/* Status message when processing */}
                {responding[invitation.id] && (
                  <div className="response-status">
                    <p>Processing your response...</p>
                  </div>
                )}
              </div>
              
              <div className="invitation-actions">
                <button 
                  onClick={() => handleRespond(invitation.id, true)}
                  className="accept-btn"
                  disabled={responding[invitation.id]}
                >
                  {responding[invitation.id] ? 'Accepting...' : 'Accept'}
                </button>
                <button 
                  onClick={() => handleRespond(invitation.id, false)}
                  className="decline-btn"
                  disabled={responding[invitation.id]}
                >
                  {responding[invitation.id] ? 'Declining...' : 'Decline'}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default GroupInvitations;