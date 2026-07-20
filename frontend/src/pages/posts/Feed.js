// Feed.js
import { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import PostForm from '../../components/posts/PostForm';
import PostCard from '../../components/posts/PostCard';
import { getFeed } from '../../api/posts';
import { getMyGroups } from '../../api/groups';
import { useAuth } from '../../context/AuthContext';
import './Feed.css';
import { post } from '../../api/useApi';

export default function Feed({ onOpenCloseFriendsModal }) {
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const { user } = useAuth();
  const navigate = useNavigate();

  const [groupsMap, setGroupsMap] = useState({});

  const loadFeed = useCallback(async () => {
    try {
      setLoading(true);
      const data = await getFeed();
      setPosts(data || []);
    } catch (err) {
      console.error('Error fetching posts:', err);
      setError(err.response?.data?.message || err.message || 'Failed to load posts');
      setPosts([]);
    } finally {
      setLoading(false);
    }
  }, [user?.id]);

  useEffect(() => {
    setLoading(true);
    loadFeed();
  }, [loadFeed]);

  useEffect(() => {
    const fetchGroups = async () => {
      try {
        const myGroups = await getMyGroups();
        const map = {};
        (myGroups || []).forEach(g => {
          map[g.id] = g.name;
        });
        setGroupsMap(map);
      } catch (err) {
        console.error('Error fetching groups:', err);
      }
    };
    fetchGroups();
  }, []);

  // Handle new post from PostForm
  const handleNewPost = async (createdPost) => {
    if (createdPost) {
      setPosts(prev => [createdPost, ...prev]);
      return;
    }

    // fallback: refetch feed
    try {
      const data = await getFeed();
      setPosts(data || []);
    } catch (err) {
      console.error('Error creating post:', err);
      setError(err.response?.data?.message || err.message || 'Failed to create post');
    }
  };
  const logPost = (sand) => {
      console.log(sand)
  }

  // Listen for websocket messages
  useEffect(() => {
    const handler = (e) => {
      const data = e.detail;
      if (!data || !data.type) return;

      if (data.type === 'new_post') {
        const post = data.payload;
        if (!post) return;
        setPosts(prev => [post, ...prev]);
      }
    };

    window.addEventListener('websocketMessage', handler);
    return () => window.removeEventListener('websocketMessage', handler);
  }, []);

  if (loading) return <div className="loading">Loading posts...</div>;
  if (error) return <div className="error">Error: {error}</div>;

  return (
    <div className="feed-container">
      {logPost(posts)}
      {/* Post creation form */}
      {user && <PostForm onPostCreated={handleNewPost} onOpenCloseFriendsModal={onOpenCloseFriendsModal} />}

      <div className="feed-main">
        {posts.length > 0 ? (
          posts.map(post => (
            <PostCard 
              key={post.id} 
              post={post} 
              groupName={post.group_id ? groupsMap[post.group_id] : null}
            />
          ))
        ) : (
          <div className="no-posts">No posts to display</div>
        )}
      </div>
    </div>
  );
}