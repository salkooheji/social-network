import React, { useEffect, useState, useCallback } from 'react';
import { Link } from 'react-router-dom';
import './UserListModal.css';

// Props:
// isOpen: boolean
// onClose: () => void
// title: "Followers" | "Following"
// fetchFunction: (userId:number) => Promise<array|{data:array}>
// userId: number
export default function UserListModal({
  isOpen,
  onClose,
  title = 'Users',
  fetchFunction,
  userId
}) {
  const [loading, setLoading] = useState(false);
  const [people, setPeople] = useState([]);
  const [error, setError] = useState('');

  const normalize = useCallback((arr = []) => {
    return arr
      .map((u) => ({
        id: u.id ?? u.user_id ?? u.userId,
        firstName: u.firstName ?? u.first_name ?? '',
        lastName: u.lastName ?? u.last_name ?? '',
        username: u.username ?? u.handle ?? '',
        avatar: u.avatar ?? u.avatar_url ?? '/default-avatar.png'
      }))
      .filter((u) => Number.isFinite(u.id));
  }, []);

  const load = useCallback(async () => {
    if (!isOpen || !userId || !fetchFunction) return;
    try {
      setLoading(true);
      setError('');
      const raw = await fetchFunction(userId);
      const arr = Array.isArray(raw) ? raw : (raw?.data || raw?.users || []);
      setPeople(normalize(arr));
    } catch (e) {
      console.error('UserListModal load error:', e);
      setError('Failed to load users');
      setPeople([]);
    } finally {
      setLoading(false);
    }
  }, [isOpen, userId, fetchFunction, normalize]);

  // fetch when opened
  useEffect(() => {
    load();
  }, [load]);

  // esc to close
  useEffect(() => {
    if (!isOpen) return;
    const onKey = (e) => e.key === 'Escape' && onClose?.();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  return (
    <div className="ulist-backdrop" onClick={onClose}>
      <div className="ulist-modal" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
        <div className="ulist-header">
          <h3 className="ulist-title">{title}</h3>
          <button className="ulist-close" onClick={onClose} aria-label="Close">×</button>
        </div>

        <div className="ulist-body">
          {loading ? (
            <div className="ulist-loading">Loading…</div>
          ) : error ? (
            <div className="ulist-error">{error}</div>
          ) : people.length === 0 ? (
            <div className="ulist-empty">No users to show</div>
          ) : (
            <ul className="ulist-list">
              {people.map((p) => (
                <li key={p.id} className="ulist-item">
                  <Link to={`/profile/${p.id}`} className="ulist-link" onClick={onClose}>
                    <img className="ulist-avatar" src={p.avatar || '/default-avatar.png'} alt="" onError={(e)=>{e.currentTarget.src='/default-avatar.png';}}/>
                    <div className="ulist-meta">
                      <div className="ulist-name">
                        {(p.firstName || p.lastName)
                          ? `${p.firstName ?? ''} ${p.lastName ?? ''}`.trim()
                          : (p.username || 'User')}
                      </div>
                      {p.username && <div className="ulist-handle">@{p.username}</div>}
                    </div>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
}
