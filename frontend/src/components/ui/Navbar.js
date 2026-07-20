// components/layout/NavBar.js
import { Link, useLocation } from 'react-router-dom';
import { logout } from '../../api/auth';
import { useAuth } from '../../context/AuthContext';
import NotificationIcon from '../notifications/NotificationIcon';
import UserSearch from '../users/UserSearch';
import { useState } from 'react';
import './NavBar.css';

export default function Navbar() {
  const { user } = useAuth();
  const location = useLocation();
  const onProfilePage = location.pathname === '/profile';
  const [menuOpen, setMenuOpen] = useState(false);

  // Close menu when route is profile/back etc. (optional enhancement)
  const closeMenu = () => setMenuOpen(false);

  return (
    <nav className={`navbar ${!user ? 'centered-navbar' : ''}`}>
      <div className="navbar-inner">
        {/* Brand + (on small screens) burger */}
        <div className="navbar-brand">
          <Link to="/" className="logo" onClick={closeMenu}>
            SocialNetwork
          </Link>

          {/* Burger shows at <= 980px */}
          {user && (
            <button
              className="navbar-toggle"
              aria-label="Toggle navigation"
              aria-expanded={menuOpen}
              onClick={() => setMenuOpen(v => !v)}
            >
              ☰
            </button>
          )}
        </div>

        {/* Search (flexible width; collapses under burger row on small screens) */}
        {user && (
          <div className="navbar-search">
            <UserSearch />
          </div>
        )}

        {/* Links (collapse on tablet/mobile) */}
        {user && (
          <div className={`navbar-links ${menuOpen ? 'is-open' : ''}`}>
            {onProfilePage ? (
              <Link to="/" className="nav-link" onClick={closeMenu}>Back</Link>
            ) : (
              <Link to="/profile" className="nav-link" onClick={closeMenu}>Profile</Link>
            )}

            <Link to="/chat" className="nav-link" onClick={closeMenu}>Chat</Link>

            <div className="nav-dropdown">
              <span className="nav-link">Groups ▾</span>
              <div className="dropdown-content">
                <Link to="/group-chat" className="dropdown-link" onClick={closeMenu}>Group Chat</Link>
                <Link to="/groups" className="dropdown-link" onClick={closeMenu}>My Groups</Link>
                <Link to="/groups/browse" className="dropdown-link" onClick={closeMenu}>Browse Groups</Link>
                <Link to="/groups/invitations" className="dropdown-link" onClick={closeMenu}>Invitations</Link>
              </div>
            </div>

            <span className="nav-icon">
              <NotificationIcon />
            </span>

            <button onClick={logout} className="logout-btn">Logout</button>
          </div>
        )}
      </div>
    </nav>
  );
}
