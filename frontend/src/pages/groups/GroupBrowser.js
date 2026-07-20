import React, { useState, useEffect } from 'react';
import { browsePublicGroups, joinPublicGroup, requestToJoinGroup } from '../../api/groups';
import { useAuth } from '../../context/AuthContext';
import './GroupBrowser.css';

const GroupBrowser = () => {
  const [groups, setGroups] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const { user } = useAuth();

  useEffect(() => {
    fetchPublicGroups();
  }, []);

  const fetchPublicGroups = async () => {
    setLoading(true);
    try {
      const publicGroups = await browsePublicGroups();
      setGroups(publicGroups || []);
    } catch (err) {
      setError('Failed to load groups');
      console.error('Error fetching public groups:', err);
      setGroups([]);
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = (e) => {
    setSearchTerm(e.target.value);
  };

  const handleJoin = async (groupId, isPublic) => {
    try {
      if (isPublic) {
        await joinPublicGroup(groupId);
        // Update the local state to reflect the join
        setGroups(prevGroups => 
          prevGroups.map(group => 
            group.id === groupId ? { ...group, isMember: true } : group
          )
        );
      } else {
        // For private groups, send a join request
        await requestToJoinGroup(groupId);
        setGroups(prevGroups => 
          prevGroups.map(group => 
            group.id === groupId ? { ...group, hasRequested: true } : group
          )
        );
      }
      setError('');
    } catch (err) {
      setError(isPublic ? 'Failed to join group' : 'Failed to send join request');
      console.error('Error:', err);
    }
  };

  const filteredGroups = groups 
    ? groups.filter(group =>
        group.name.toLowerCase().includes(searchTerm.toLowerCase())
      )
    : [];

  if (loading) return <div className="group-browser-loading">Loading groups...</div>;

  return (
    <div className="group-browser">
      <h2>Browse Groups</h2>
      
      {error && <div className="error-message">{error}</div>}
      
      <div className="search-container">
        <input
          type="text"
          placeholder="Search groups..."
          value={searchTerm}
          onChange={handleSearch}
          className="search-input"
        />
      </div>
      
      <div className="groups-grid">
        {filteredGroups.length === 0 ? (
          <div className="no-groups">No groups found</div>
        ) : (
          filteredGroups.map(group => (
            <div key={group.id} className="group-card">
              <div className="group-info">
                <h3>{group.name}</h3>
                <p className="group-type">{group.isPublic ? 'Public Group' : 'Private Group'}</p>
                <p className="group-members">{group.memberCount || 0} members</p>
                <p className="group-description">{group.description || 'No description'}</p>
              </div>
              
              <div className="group-actions">
                {group.isMember ? (
                  <span className="already-member">Joined</span>
                ) : group.hasRequested ? (
                  <span className="request-pending">Request Pending</span>
                ) : (
                  <button 
                    onClick={() => handleJoin(group.id, group.isPublic)}
                    className={group.isPublic ? "join-btn" : "request-btn"}
                  >
                    {group.isPublic ? 'Join Group' : 'Request to Join'}
                  </button>
                )}
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
};

export default GroupBrowser;