import React, { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { getMyGroups } from '../../api/groups';
import './GroupList.css';

export default function GroupList() {
  const [groups, setGroups] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const navigate = useNavigate();

  const fetchGroups = async () => {
    try {
      setLoading(true);
      const data = await getMyGroups();
      setGroups(data || []);
    } catch (err) {
      setError('Failed to load groups');
      console.error('Error fetching groups:', err);
      setGroups([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchGroups();
  }, []);

  // ✅ listen for new groups
  useEffect(() => {
    const handleNewGroup = (evt) => {
      const newGroup = evt.detail;
      setGroups(prev => {
        if (!prev) return [newGroup];
        if (prev.some(g => g.id === newGroup.id)) return prev;
        return [...prev, newGroup];
      });
    };
    window.addEventListener('newGroup', handleNewGroup);
    return () => window.removeEventListener('newGroup', handleNewGroup);
  }, []);

  // ✅ listen for navigation event
  useEffect(() => {
    const handleNavigate = (evt) => {
      const groupId = evt.detail;
      navigate(`/group-chat/${groupId}`, { state: { newGroupCreated: true } });
    };
    window.addEventListener('navigateToGroup', handleNavigate);
    return () => window.removeEventListener('navigateToGroup', handleNavigate);
  }, [navigate]);

  if (loading) {
    return <div className="groups-loading">Loading groups...</div>;
  }

  if (error) {
    return <div className="groups-error">{error}</div>;
  }

  return (
    <div className="groups-container">
      <h2>My Groups</h2>
      
      <div className="groups-nav">
        <Link to="/groups/browse" className="browse-groups-btn">
          Browse Public Groups
        </Link>
        {/* 🔥 Removed "+ Create New Group" button */}
      </div>
      
      {groups && groups.length === 0 ? (
        <div className="no-groups-message">
          <p>You're not a member of any groups yet.</p>
          <Link to="/groups/browse" className="browse-link">
            Browse public groups to join
          </Link>
        </div>
      ) : (
        <ul className="groups-list">
          {groups && groups.map(g => (
            <li
              key={g.id}
              className="group-item"
              onClick={() => navigate(`/group-chat/${g.id}`)} // ✅ navigate directly
            >
              <span className="group-name">{g.name}</span>
              <span className="member-count">{g.memberCount || 0} members</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}