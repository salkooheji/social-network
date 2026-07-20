import { useParams } from 'react-router-dom';
import { useEffect, useState } from 'react';
import { getPost } from '../../api/posts';

export default function PostDetail() {
  const { id } = useParams();
  const [post, setPost] = useState(null);

  useEffect(() => {
    const fetchPost = async () => {
      try {
        const data = await getPost(id);
        setPost(data);
      } catch (error) {
        console.error('Failed to fetch post:', error);
      }
    };
    fetchPost();
  }, [id]);

  if (!post) return <div className="loading">Loading...</div>;

  return (
    <div className="post-detail">
      <div className="post-detail-card">
        <div className="post-detail-header">
          <div className="post-detail-author">
            {/* If you have avatar: <img src={post.user.avatarUrl} alt="" className="post-detail-avatar" /> */}
            <h3 className="post-detail-name">{post.user?.name ?? 'Unknown User'}</h3>
          </div>
          <div className="post-detail-meta">
            {post.createdAt && <span>{new Date(post.createdAt).toLocaleString()}</span>}
            {post.privacy && <span className={`badge badge-${post.privacy}`}>{post.privacy}</span>}
          </div>
        </div>
both 
        <div className="post-detail-content">
          <p>{post.content}</p>
        </div>

        {/* Comments area hook */}
        <div className="post-detail-comments">
          {/* Add comments UI here */}
        </div>
      </div>
    </div>
  );
}
