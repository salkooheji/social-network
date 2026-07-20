import { useState, useEffect, useCallback, useRef } from 'react';
import { followUser, unfollowUser, getUser, checkFollowStatus, getFollowers, getFollowing } from '../../api/users';
import UserListModal from '../users/UserListModal'; // Add this import
import './UserProfile.css';

export default function UserProfile({ user, isCurrentUser, onFollowUpdate }) {
  const [followStatus, setFollowStatus] = useState('not_following');
  const [followersCount, setFollowersCount] = useState(user?.followers || 0);
  const [isLoading, setIsLoading] = useState(false);
  const [showFollowersModal, setShowFollowersModal] = useState(false); // Add this state
  const [showFollowingModal, setShowFollowingModal] = useState(false); // Add this state
  const followBusyRef = useRef(false);

  // Add this function to refresh follow status
  const refreshFollowStatus = useCallback(async () => {
    if (!user?.id || isCurrentUser) return;
    
    try {
      console.log(`[DEBUG] Refreshing follow status for user ${user.id}`);
      const status = await checkFollowStatus(user.id);
      console.log(`[DEBUG] Received follow status from backend: ${status}`);
      setFollowStatus(status);
    } catch (error) {
      console.error('[DEBUG] Failed to refresh follow status:', error);
    }
  }, [user?.id, isCurrentUser]);

  useEffect(() => {
    console.log(`[DEBUG] Initializing UserProfile for user ${user?.id}`);
    console.log(`[DEBUG] Current followStatus: ${followStatus}`);
    
    const fetchInitialStatus = async () => {
      if (!user?.id || isCurrentUser) return;
      
      try {
        setIsLoading(true);
        console.log(`[DEBUG] Fetching initial follow status for user ${user.id}`);
        await refreshFollowStatus();
      } finally {
        setIsLoading(false);
      }
    };

    setFollowersCount(user?.followers || 0);
    
    if (!isCurrentUser) {
      fetchInitialStatus();
    }
    
    return () => {
      console.log(`[DEBUG] Cleaning up UserProfile for user ${user?.id}`);
    };
  }, [user, isCurrentUser]);

  // Add this useEffect to periodically check for status updates
  useEffect(() => {
    if (isCurrentUser || !user?.id) return;
    
    console.log(`[DEBUG] Setting up status poller. Current status: ${followStatus}`);
    
    // Check every 5 seconds if status is pending
    const intervalId = setInterval(() => {
      console.log(`[DEBUG] Periodic check - current status: ${followStatus}`);
      if (followStatus === 'pending') {
        console.log(`[DEBUG] Status is pending - refreshing...`);
        refreshFollowStatus();
      }
    }, 5000); // 5 seconds
    
    return () => {
      console.log(`[DEBUG] Clearing interval for user ${user.id}`);
      clearInterval(intervalId);
    };
  }, [followStatus, user?.id, isCurrentUser, refreshFollowStatus]);

  const handleFollow = async () => {
    if (!user?.id) return;
    if (followBusyRef.current) return;   // hard guard against double-clicks
    followBusyRef.current = true;
    
    setIsLoading(true);
    try {
      console.log(`[DEBUG] Handling follow action. Current status: ${followStatus}`);
      
      if (followStatus === 'accepted' || followStatus === 'pending') {
        try {
          await unfollowUser(user.id);
        } catch (e) {
          console.error('Unfollow error:', e);
        }
      } else {
        try {
          await followUser(user.id);
        } catch (e) {
          console.error('Follow error:', e);
        }
      }

      // Instantly update button and state
      try {
        await refreshFollowStatus();
        const updatedUser = await getUser(user.id);
        setFollowersCount(updatedUser.followers);
      } catch (e) {
        console.error('Refresh error:', e);
      }
    } catch (error) {
      console.error('[DEBUG] Follow action failed:', error);
    } finally {
      setIsLoading(false);
      followBusyRef.current = false;
    }
  };

  if (!user) return <div className="user-profile">User not found</div>;

  return (
    <>
      <div className="user-profile">
        <div className="profile-header">
          <img 
            src={user.avatar || '/default-avatar.png'} 
            alt={`${user.firstName}'s avatar`}
            className="profile-avatar"
            onError={(e) => e.target.src = '/default-avatar.png'}
          />
          <div className="profile-info">
            <h2>{user.firstName} {user.lastName}</h2>
            <p className="username">@{user.nickname || user.firstName.toLowerCase()}</p>
            {user.dob && (
              <p className="dob">
                Born {new Date(user.dob).toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' })}
              </p>
            )}
            <p className="bio">{user.aboutMe || 'No bio yet'}</p>
          </div>
        </div>

        <div className="profile-stats">
          <div 
            className="stat clickable" 
            onClick={() => setShowFollowersModal(true)}
          >
            <span className="stat-number">{followersCount}</span>
            <span className="stat-label">Followers</span>
          </div>
          <div 
            className="stat clickable"
            onClick={() => setShowFollowingModal(true)}
          >
            <span className="stat-number">{user.following || 0}</span>
            <span className="stat-label">Following</span>
          </div>
          <div className="stat">
            <span className="stat-number">{user.postsCount}</span>
            <span className="stat-label">Posts</span>
          </div>
        </div>

        {!isCurrentUser && (
          <div className="profile-actions">
            <button
              onClick={(e) => { e.stopPropagation(); handleFollow(); }}
              className={`follow-btn ${followStatus === 'accepted' ? 'following' : ''} ${followStatus === 'pending' ? 'pending' : ''}`}
              disabled={isLoading}
            >
              {isLoading ? 'Loading...' : 
                followStatus === 'accepted' ? (
                  <>
                    <span className="check-icon">✓</span> Following
                  </>
                ) : followStatus === 'pending' ? (
                  'Requested'
                ) : 'Follow'
              }
            </button>

            {followStatus === 'accepted' && (
              <button 
                className="message-btn"
                onClick={() => window.location.href = `/chat/${user.id}`}
              >
                Message
              </button>
            )}
          </div>
        )}
      </div>

      {/* Add the modals */}
      <UserListModal
        isOpen={showFollowersModal}
        onClose={() => setShowFollowersModal(false)}
        title="Followers"
        fetchFunction={getFollowers}
        userId={user.id}
      />
      
      <UserListModal
        isOpen={showFollowingModal}
        onClose={() => setShowFollowingModal(false)}
        title="Following"
        fetchFunction={getFollowing}
        userId={user.id}
      />
    </>
  );
}