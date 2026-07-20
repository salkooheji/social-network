import React, { useEffect, useState } from 'react';
import { getAllUsers } from '../../api/users';
import { updateGroupMembers } from '../../api/groups';
import UserAvatar from '../users/UserAvatar';
import './UserSelectionModal.css'; // reuse your modal styles

const GroupMembersModal = ({ isOpen, onClose, groupId, currentMembers = [], onSaved, isOwner }) => {
  const [allUsers, setAllUsers] = useState([]);
  const [filtered, setFiltered] = useState([]);
  const [search, setSearch] = useState('');
  const [checkedMap, setCheckedMap] = useState({}); // userId -> bool
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  // Build set of current member IDs for quick lookups
  useEffect(() => {
    const map = {};
    (currentMembers || []).forEach(u => { map[u.id] = true; });
    setCheckedMap(map);
  }, [currentMembers, isOpen]);

  // Load all users when modal opens
  useEffect(() => {
    if (!isOpen) return;
    setLoading(true);
    (async () => {
      try {
        const users = await getAllUsers();
        setAllUsers(users || []);
        setFiltered((users || []).filter(u => true)); // copy
      } catch (err) {
        console.error('Failed to load users', err);
        setAllUsers([]);
        setFiltered([]);
      } finally {
        setLoading(false);
      }
    })();
  }, [isOpen]);

  useEffect(() => {
    if (search.trim() === '') {
      setFiltered(allUsers);
    } else {
      const s = search.toLowerCase();
      setFiltered(allUsers.filter(u => (`${u.firstName} ${u.lastName}`).toLowerCase().includes(s)));
    }
  }, [search, allUsers]);

  const toggleCheck = (userId) => {
    setCheckedMap(prev => ({ ...prev, [userId]: !prev[userId] }));
  };

  const handleSave = async () => {
    setError('');
    setSaving(true);
    try {
      const currentIds = (currentMembers || []).map(m => m.id);
      const checkedIds = Object.keys(checkedMap).filter(k => checkedMap[k]).map(k => parseInt(k, 10));
  
      const add = checkedIds.filter(id => !currentIds.includes(id));
      const remove = currentIds.filter(id => !checkedIds.includes(id));
  
      // Nothing to change
      if (add.length === 0 && remove.length === 0) {
        setSaving(false);
        onClose();
        return;
      }
  
      const res = await updateGroupMembers(groupId, { add, remove });
      
      // Show success message
      setError(''); // Clear any previous errors
      
      // Call the onSaved callback with the response
      if (onSaved) {
        onSaved(res);
      }
      
      // Close the modal after a short delay
      setTimeout(() => {
        onClose();
      }, 1000);
      
    } catch (err) {
      console.error('Failed to update members', err);
      setError(err.response?.data?.error || err.message || 'Failed to update members');
      setSaving(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="modal-backdrop">
      <div className="user-selection-modal">
        <div className="modal-header">
          <h2>Manage Members</h2>
          <button className="close-button" onClick={onClose}>&times;</button>
        </div>

        <div className="modal-body">
          {error && <div className="error-message">{error}</div>}

          <div className="form-group">
            <label>Search users</label>
            <input
              className="search-input"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Find users to add/remove..."
              autoFocus
            />
          </div>

          <div className="users-list">
            {loading ? (
              <div className="loading">Loading users...</div>
            ) : filtered.length === 0 ? (
              <div className="no-users">No users found</div>
            ) : (
              filtered.map(u => {
                // hide current user out of selection? we will show but allow toggling
                const checked = !!checkedMap[u.id];
                return (
                  <label key={u.id} className="user-item" style={{cursor: (!isOwner && checked) ? 'not-allowed' : 'pointer',opacity: (!isOwner && checked) ? 0.6 : 1}}
                  title={!isOwner && checked ? "Only the group owner can remove members" : ""} >
                    <div className="user-info" style={{ alignItems: 'center' }}>
                      <input
                        type="checkbox"
                        checked={checked}
                        disabled={!isOwner && checked}   // ✅ regular members can’t uncheck existing ones
                        onChange={() => toggleCheck(u.id)}
                        style={{ marginRight: 12 }}
                      />
                      <UserAvatar user={u} size={40} />
                      <div className="user-details" style={{ marginLeft: 12 }}>
                        <div className="user-name">{u.firstName} {u.lastName}</div>
                        <div style={{ fontSize: 12, color: '#777' }}>{u.email}</div>
                      </div>
                    </div>
                  </label>
                );
              })
            )}
          </div>
        </div>

        <div className="modal-footer">
          <button className="cancel-button" onClick={onClose} disabled={saving}>Cancel</button>
          <button
            onClick={handleSave}
            style={{
              marginLeft: 12,
              padding: '10px 18px',
              borderRadius: 8,
              backgroundColor: '#1877f2',
              color: 'white',
              border: 'none',
              cursor: 'pointer'
            }}
            disabled={saving}
          >
            {saving ? 'Saving...' : 'Save changes'}
          </button>
        </div>
      </div>
    </div>
  );
};

export default GroupMembersModal;
