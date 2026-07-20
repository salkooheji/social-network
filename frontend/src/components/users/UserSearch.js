// components/users/UserSearch.js
import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { getAllUsers } from '../../api/users';
import UserAvatar from './UserAvatar';
import './UserSearch.css';

const UserSearch = () => {
  const [searchTerm, setSearchTerm] = useState('');
  const [users, setUsers] = useState([]);
  const [filteredUsers, setFilteredUsers] = useState([]);
  const [isDropdownOpen, setIsDropdownOpen] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const navigate = useNavigate();

  useEffect(() => {
    const fetchUsers = async () => {
      setIsLoading(true);
      try {
        const allUsers = await getAllUsers();
        setUsers(allUsers);
      } catch (error) {
        console.error('Failed to fetch users for search', error);
      } finally {
        setIsLoading(false);
      }
    };

    fetchUsers();
  }, []);

  useEffect(() => {
    if (searchTerm.trim() === '') {
      setFilteredUsers([]);
      setIsDropdownOpen(false);
    } else {
      const filtered = users.filter(user =>
        `${user.firstName} ${user.lastName}`.toLowerCase().includes(searchTerm.toLowerCase())
      );
      setFilteredUsers(filtered);
      setIsDropdownOpen(true);
    }
  }, [searchTerm, users]);

  const handleInputChange = (e) => {
    setSearchTerm(e.target.value);
  };

  const handleResultClick = (user) => {
    setSearchTerm('');
    setIsDropdownOpen(false);
    navigate(`/profile/${user.id}`);
  };

  const handleBlur = () => {
    // We use setTimeout to allow the click on a result to fire before closing
    setTimeout(() => setIsDropdownOpen(false), 200);
  };

  return (
    <div className="user-search-container">
      <input
        type="text"
        placeholder="Search users..."
        value={searchTerm}
        onChange={handleInputChange}
        onBlur={handleBlur}
        onFocus={() => searchTerm.trim() !== '' && setIsDropdownOpen(true)}
        className="user-search-input"
      />
      {isDropdownOpen && (
        <div className="user-search-dropdown">
          {isLoading ? (
            <div className="search-loading">Loading...</div>
          ) : filteredUsers.length > 0 ? (
            filteredUsers.map(user => (
              <div
                key={user.id}
                className="user-search-result"
                onClick={() => handleResultClick(user)}
              >
                <UserAvatar user={user} size={30} />
                <span className="user-search-name">{user.firstName} {user.lastName}</span>
              </div>
            ))
          ) : (
            <div className="no-search-results">No users found</div>
          )}
        </div>
      )}
    </div>
  );
};

export default UserSearch;