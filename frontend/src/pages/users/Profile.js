import { useEffect, useState } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import UserProfile from '../../components/users/UserProfile';
import PostCard from '../../components/posts/PostCard';
import {
  getUser,
  getUserPosts,
  getFollowers,
  getFollowing,
  checkFollowStatus
} from '../../api/users';
import { useAuth } from '../../context/AuthContext';
import './Profile.css';
import NotFound from '../../pages/NotFound';

const toArray = (val) => {
  if (Array.isArray(val)) return val;
  if (val && Array.isArray(val.data)) return val.data;
  if (val && Array.isArray(val.posts)) return val.posts;
  return [];
};

export default function Profile() {
  const { userId: userIdParam } = useParams();
  const parsedUserId = userIdParam ? parseInt(userIdParam, 10) : null;
  const navigate = useNavigate(); // Add navigate hook

  const [profileUser, setProfileUser] = useState(null);
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [postsLoading, setPostsLoading] = useState(true);
  const [followStatus, setFollowStatus] = useState(null);
  const [error, setError] = useState(null); // Add error state

  const { user: currentUser, logout } = useAuth(); // Get logout function from auth context

  const isCurrentUser =
    !parsedUserId || (currentUser && currentUser.id === parsedUserId);

  // Function to handle session invalidation
  const handleSessionInvalidation = () => {
    logout();
    navigate('/login?message=session_invalidated');
  };

  useEffect(() => {
    let cancelled = false;

    const fetchProfileData = async () => {
      try {
        setLoading(true);
        setPostsLoading(true);
        setError(null); // Reset error state

        const idToUse = parsedUserId ?? currentUser?.id;
        if (!idToUse) {
          if (!cancelled) setProfileUser(null);
          return;
        }

        // Base data in parallel
        const [userDataRaw, followers, following] = await Promise.all([
          parsedUserId ? getUser(parsedUserId) : Promise.resolve(currentUser),
          getFollowers(idToUse),
          getFollowing(idToUse),
        ]);

        if (!userDataRaw) {
          if (!cancelled) setProfileUser(null);
          return;
        }

        // Normalize fields
        const firstName = userDataRaw.first_name ?? userDataRaw.firstName ?? 'Unknown';
        const lastName  = userDataRaw.last_name  ?? userDataRaw.lastName  ?? 'User';
        const bio       = userDataRaw.about_me   ?? userDataRaw.bio       ?? '';
        const avatar    = userDataRaw.avatar     ?? '/default-avatar.png';
        const isPublic  = userDataRaw.is_public  ?? userDataRaw.isPublic  ?? true;

        // Determine follow status for THIS run (avoid stale state)
        let statusForThisRun = 'accepted';
        if (!isCurrentUser) {
          try {
            statusForThisRun = await checkFollowStatus(idToUse);
          } catch {
            statusForThisRun = 'not_following';
          }
        }
        if (!cancelled) setFollowStatus(statusForThisRun);

        if (!cancelled) {
          setProfileUser({
            ...userDataRaw,
            firstName,
            lastName,
            bio,
            avatar,
            followers: followers?.length || 0,
            following: following?.length || 0,
            isPublic,
            postsCount: userDataRaw.post_count || userDataRaw.postsCount || 0,
          });
        }

        // Visibility and posts
        const canSeePosts = isPublic || isCurrentUser || statusForThisRun === 'accepted';
        if (canSeePosts) {
          const raw = await getUserPosts(idToUse);

          // <-- THIS is the key fix: unwrap any shape
          const arr = toArray(raw);

          // Map your actual keys so PostCard always gets what it needs
          const normalized = arr.map(p => ({
            id: p.id ?? p.post_id ?? p.uuid,
            authorId: p.userId ?? p.user_id ?? p.authorId ?? p.author_id ?? null,
            title: p.title ?? p.caption ?? '',
            content: p.content ?? p.text ?? p.post_text ?? '',
            imageUrl: p.imageUrl ?? p.image_url ?? p.media_url ?? null,
            createdAt: p.createdAt ?? p.created_at ?? p.created ?? null,
            likesCount: p.likesCount ?? p.likes_count ?? p.likes ?? 0,
            commentsCount: p.commentsCount ?? p.comments_count ?? p.comments ?? 0,
            privacy: p.privacy ?? p.visibility ?? 'public',
            // keep rest in case PostCard uses them
            ...p,
          }));

          if (!cancelled) {
            console.log('[Profile] posts raw/arr/normalized:', raw, arr, normalized);
            setPosts(normalized);
            setProfileUser(prev => prev ? { ...prev, postsCount: normalized.length } : prev);
          }
        } else {
          if (!cancelled) {
            setPosts([]);
          }
        }
      } catch (error) {
        if (!cancelled) {
          console.error('Error fetching profile data:', error);
          
          // Check if it's an authentication error
          if (error.response?.status === 401 || error.message?.includes('Unauthorized')) {
            handleSessionInvalidation();
          } else {
            setError('Failed to load profile data');
          }
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
          setPostsLoading(false);
        }
      }
    };

    if (currentUser) fetchProfileData();
    return () => { cancelled = true; };
  }, [parsedUserId, currentUser, navigate, logout]); // Add navigate and logout to dependencies

  const handleFollowStatusChange = async () => {
    try {
      const idToUse = parsedUserId ?? currentUser?.id;
      const status = await checkFollowStatus(idToUse);
      setFollowStatus(status);

      if (status === 'accepted') {
        setPostsLoading(true);
        const raw = await getUserPosts(idToUse);
        const arr = toArray(raw);
        const normalized = arr.map(p => ({
          id: p.id ?? p.post_id ?? p.uuid,
          authorId: p.userId ?? p.user_id ?? p.authorId ?? p.author_id ?? null,
          title: p.title ?? p.caption ?? '',
          content: p.content ?? p.text ?? p.post_text ?? '',
          imageUrl: p.imageUrl ?? p.image_url ?? p.media_url ?? null,
          createdAt: p.createdAt ?? p.created_at ?? p.created ?? null,
          likesCount: p.likesCount ?? p.likes_count ?? p.likes ?? 0,
          commentsCount: p.commentsCount ?? p.comments_count ?? p.comments ?? 0,
          privacy: p.privacy ?? p.visibility ?? 'public',
          ...p,
        }));
        setPosts(normalized);
        setProfileUser(prev => prev ? { ...prev, postsCount: normalized.length } : prev);
        setPostsLoading(false);
      }
    } catch (error) {
      console.error('Error updating follow status:', error);
      
      // Check if it's an authentication error
      if (error.response?.status === 401 || error.message?.includes('Unauthorized')) {
        handleSessionInvalidation();
      }
    }
  };

  if (loading) return <div className="loading-spinner">Loading profile...</div>;
  if (!profileUser) return <NotFound />;
  if (error) return <div className="error-message">{error}</div>;

  const canSeePosts =
    profileUser.isPublic || isCurrentUser || followStatus === 'accepted';

  return (
    <div className="profile-container">
      <div className="profile-main">
        <div className="profile-top">
          {isCurrentUser && (
            <div className="profile-edit-link">
              <Link to="/profile/edit" className="edit-button">Edit Profile</Link>
            </div>
          )}

          <div className="user-profile">
            <UserProfile
              user={profileUser}
              isCurrentUser={isCurrentUser}
              onFollowUpdate={handleFollowStatusChange}
            />
          </div>
        </div>

        <div className="profile-feed">
          <h2 className="section-title">
            Posts ({posts.length})
          </h2>

          {!canSeePosts ? (
            <div className="private-posts-message">
              {followStatus === 'pending' ? (
                <>
                  <h3>Follow Request Pending</h3>
                  <p>Your follow request is waiting for approval</p>
                </>
              ) : (
                <>
                  <h3>This profile is private</h3>
                  <p>Follow this account to see their posts</p>
                </>
              )}
            </div>
          ) : postsLoading ? (
            <div className="loading-spinner">Loading posts...</div>
          ) : posts.length > 0 ? (
            <div className="posts-grid">
              {posts.map((post) => (
                <PostCard
                  key={post.id ?? `${post.createdAt}-${post.title ?? ''}`}
                  post={post}
                />
              ))}
            </div>
          ) : (
            <div className="no-posts">No posts yet</div>
          )}
        </div>
      </div>
    </div>
  );
}