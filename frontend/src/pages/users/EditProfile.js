import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import { updateProfile } from '../../api/users';
import './Profile.css';

const EditProfile = () => {
  const { user, updateUser } = useAuth();
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    first_name: '',
    last_name: '',
    dob: '',
    nickname: '',
    about_me: '',
    avatar: '',    // new: optional
    is_public: true // new: optional
  });
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});

  // populate form with user data
  useEffect(() => {
    if (!user) return;
    const rawDob = user.dob ?? user.date_of_birth ?? user.dateOfBirth;
    const dob = rawDob ? new Date(rawDob).toISOString().split('T')[0] : '';

    setFormData({
      first_name: user.first_name ?? user.firstName ?? '',
      last_name: user.last_name ?? user.lastName ?? '',
      dob,
      nickname: user.nickname ?? user.nickName ?? '',
      about_me: user.about_me ?? user.bio ?? user.aboutMe ?? '',
      avatar: user.avatar ?? '',          // optional
      is_public: user.is_public ?? true, // optional
    });
  }, [user]);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));

    // Validate on change
    let error = '';
    if (name === 'first_name' && value.length > 50) error = 'First name must be 50 characters or less';
    if (name === 'last_name' && value.length > 50) error = 'Last name must be 50 characters or less';
    if (name === 'nickname' && value.length > 20) error = 'Nickname must be 20 characters or less';
    if (name === 'about_me' && value.length > 100) error = 'About me must be 100 characters or less';
    setErrors(prev => ({ ...prev, [name]: error }));
  };

  const handleFileChange = (e) => {
    if (e.target.files[0]) {
      const reader = new FileReader();
      reader.onloadend = () => setFormData((p) => ({ ...p, avatar: reader.result }));
      reader.readAsDataURL(e.target.files[0]);
    }
  };

  const handleToggleChange = (e) => {
    setFormData(prev => ({ ...prev, is_public: e.target.checked }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    // Validate all fields before submit
    const newErrors = {};
    if (formData.first_name.length > 50) newErrors.first_name = 'First name must be 50 characters or less';
    if (formData.last_name.length > 50) newErrors.last_name = 'Last name must be 50 characters or less';
    if (formData.nickname.length > 20) newErrors.nickname = 'Nickname must be 20 characters or less';
    if (formData.about_me.length > 100) newErrors.about_me = 'About me must be 100 characters or less';
    setErrors(newErrors);
    if (Object.keys(newErrors).length > 0) return;

    setLoading(true);
    try {
      const payload = {
        first_name: formData.first_name,
        last_name: formData.last_name,
        dob: formData.dob,
        nickname: formData.nickname,
        about_me: formData.about_me,
        avatar: formData.avatar || undefined,   // only send if changed
        is_public: formData.is_public
      };
      const updatedUser = await updateProfile(payload);
      updateUser(updatedUser);
      navigate('/profile');
      window.location.reload();
    } catch (err) {
      console.error('Profile update failed:', err);
      alert('Failed to update profile: ' + (err.message || 'Unknown error'));
    } finally {
      setLoading(false);
    }
  };

  if (!user) return <div className="loading-spinner">Loading user data...</div>;

  return (
    <div className="profile-edit-container">
      <h1>Edit Profile</h1>
      <form onSubmit={handleSubmit} className="profile-edit-form">

        {/* First Name */}
        <div className="form-group">
          <label>First Name</label>
          <input
            type="text"
            name="first_name"
            value={formData.first_name}
            onChange={handleChange}
            required
            placeholder="Enter your first name"
          />
          {errors.first_name && <div className="field-error">{errors.first_name}</div>}
        </div>

        {/* Last Name */}
        <div className="form-group">
          <label>Last Name</label>
          <input
            type="text"
            name="last_name"
            value={formData.last_name}
            onChange={handleChange}
            required
            placeholder="Enter your last name"
          />
          {errors.last_name && <div className="field-error">{errors.last_name}</div>}
        </div>

        {/* Date of Birth */}
        <div className="form-group">
          <label>Date of Birth</label>
          <input
            type="date"
            name="dob"
            value={formData.dob}
            onChange={handleChange}
          />
        </div>

        {/* Nickname */}
        <div className="form-group">
          <label>Nickname</label>
          <input
            type="text"
            name="nickname"
            value={formData.nickname}
            onChange={handleChange}
            placeholder="Choose a nickname"
          />
          {errors.nickname && <div className="field-error">{errors.nickname}</div>}
        </div>

        {/* About Me */}
        <div className="form-group">
          <label>About Me</label>
          <textarea
            name="about_me"
            value={formData.about_me}
            onChange={handleChange}
            rows="4"
            placeholder="Tell people a bit about you"
          />
          {errors.about_me && <div className="field-error">{errors.about_me}</div>}
        </div>

        {/* Avatar */}
        <div className="form-group">
          <label>Profile Picture</label>
          <input type="file" accept="image/*" onChange={handleFileChange} />
          {formData.avatar && (
            <div className="avatar-preview">
              <img src={formData.avatar} alt="Preview" />
            </div>
          )}
        </div>

        {/* Public / Private */}
        <div className="form-group">
          <label>Account Privacy</label>
          <select
            name="is_public"
            value={formData.is_public ? "public" : "private"}
            onChange={(e) =>
              setFormData(prev => ({ ...prev, is_public: e.target.value === "public" }))
            }
          >
            <option value="public">Public</option>
            <option value="private">Private</option>
          </select>
        </div>

        {/* Actions */}
        <div className="form-actions">
          <button
            type="button"
            onClick={() => navigate('/profile')}
            disabled={loading}
          >
            Cancel
          </button>
          <button type="submit" disabled={loading}>
            {loading ? 'Saving...' : 'Save Changes'}
          </button>
        </div>

      </form>
    </div>
  );
};

export default EditProfile;
