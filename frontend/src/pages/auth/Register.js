// src/pages/auth/Register.js
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { register as apiRegister } from '../../api/auth';
import './Auth.css';

export default function Register() {
  const [formData, setFormData] = useState({
    email: '',
    password: '',
    firstName: '',
    lastName: '',
    dob: '',
    avatar: '',
    nickname: '',
    aboutMe: '',
  });
  const [error, setError] = useState('');
  const [fieldErrors, setFieldErrors] = useState({});
  const [submitting, setSubmitting] = useState(false);
  const navigate = useNavigate();

  // ---------- validation ----------
  const validateField = (name, value) => {
    const next = { ...fieldErrors };

    switch (name) {
      case 'email': {
        const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        if (!value) next.email = 'Email is required';
        else if (value.length > 100) next.email = 'Email must be less than 100 characters';
        else if (!re.test(value)) next.email = 'Please enter a valid email address';
        else delete next.email;
        break;
      }
      case 'password':
        if (!value) next.password = 'Password is required';
        else if (value.trim().length < 6) next.password = 'Password must be at least 6 characters';
        else if (value.length > 50) next.password = 'Password must be less than 50 characters';
        else delete next.password;
        break;
      case 'firstName':
        if (!value.trim()) next.firstName = 'First name is required';
        else if (value.trim().length < 2) next.firstName = 'First name must be at least 2 characters';
        else if (value.trim().length > 30) next.firstName = 'First name must be less than 30 characters';
        else if (!/^[a-zA-Z\s'-]+$/.test(value.trim()))
          next.firstName = 'First name can only contain letters, spaces, apostrophes, and hyphens';
        else delete next.firstName;
        break;
      case 'lastName':
        if (!value.trim()) next.lastName = 'Last name is required';
        else if (value.trim().length < 2) next.lastName = 'Last name must be at least 2 characters';
        else if (value.trim().length > 30) next.lastName = 'Last name must be less than 30 characters';
        else if (!/^[a-zA-Z\s'-]+$/.test(value.trim()))
          next.lastName = 'Last name can only contain letters, spaces, apostrophes, and hyphens';
        else delete next.lastName;
        break;
      case 'dob': {
        if (!value) next.dob = 'Date of birth is required';
        else {
          const birth = new Date(value);
          const today = new Date();
          let age = today.getFullYear() - birth.getFullYear();
          const m = today.getMonth() - birth.getMonth();
          if (m < 0 || (m === 0 && today.getDate() < birth.getDate())) age--;
          if (age < 13) next.dob = 'You must be at least 13 years old';
          else if (age > 120) next.dob = 'Please enter a valid date of birth';
          else delete next.dob;
        }
        break;
      }
      case 'nickname':
        if (value && value.length > 20) next.nickname = 'Nickname must be less than 20 characters';
        else if (value && !/^[a-zA-Z0-9_.-]+$/.test(value))
          next.nickname = 'Only letters, numbers, dots, underscores, and hyphens';
        else delete next.nickname;
        break;
      case 'aboutMe':
        if (value && value.length > 100) next.aboutMe = 'About me must be less than 100 characters';
        else delete next.aboutMe;
        break;
      default:
        break;
    }

    setFieldErrors(next);
    return Object.keys(next).length === 0;
  };

  const validateAll = () => {
    const names = ['email', 'password', 'firstName', 'lastName', 'dob', 'nickname', 'aboutMe'];
    let ok = true;
    names.forEach((n) => {
      const valid = validateField(n, formData[n]);
      if (!valid) ok = false;
    });
    return ok;
  };

  // ---------- handlers ----------
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((p) => ({ ...p, [name]: value }));
    validateField(name, value);
  };

  const handleFileChange = (e) => {
    if (e.target.files?.[0]) {
      const reader = new FileReader();
      reader.onloadend = () => setFormData((p) => ({ ...p, avatar: reader.result }));
      reader.readAsDataURL(e.target.files[0]);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!validateAll()) {
      setError('Please fix the errors above');
      return;
    }

    setSubmitting(true);

    try {
      // If your backend expects ISO date, keep this; otherwise send as YYYY-MM-DD
      const payload = {
        ...formData,
        dob: formData.dob ? new Date(`${formData.dob}T00:00:00Z`).toISOString() : '',
      };

      await apiRegister(payload);
      navigate('/login');
    } catch (err) {
      const msg = err?.message || 'Registration failed';

      // If API normalized status to 409 (duplicate), or message implies duplicate
      if (err?.status === 409 || (/email/i.test(msg) && /(already|exists|taken|in use)/i.test(msg))) {
        setFieldErrors((p) => ({ ...p, email: 'This email is already registered' }));
      }

      setError(msg);
    } finally {
      setSubmitting(false);
    }
  };

  // ---------- render ----------
  return (
    <div className="auth-page">
      <div className="auth-container">
        <h2>Register</h2>

        {error && <div className="error-message">{error}</div>}

        <form onSubmit={handleSubmit} className="auth-form">
          <div className="form-group">
            <label>Email*</label>
            <input
              name="email"
              type="email"
              value={formData.email}
              onChange={handleChange}
              required
              className={fieldErrors.email ? 'input-error' : ''}
              placeholder="you@example.com"
            />
            {fieldErrors.email && <div className="field-error">{fieldErrors.email}</div>}
          </div>

          <div className="form-group">
            <label>Password*</label>
            <input
              name="password"
              type="password"
              value={formData.password}
              onChange={handleChange}
              required
              minLength={6}
              className={fieldErrors.password ? 'input-error' : ''}
              placeholder="••••••••"
            />
            {fieldErrors.password && <div className="field-error">{fieldErrors.password}</div>}
          </div>

          <div className="form-group">
            <label>First Name*</label>
            <input
              name="firstName"
              type="text"
              value={formData.firstName}
              onChange={handleChange}
              required
              className={fieldErrors.firstName ? 'input-error' : ''}
              placeholder="Jane"
            />
            {fieldErrors.firstName && <div className="field-error">{fieldErrors.firstName}</div>}
          </div>

          <div className="form-group">
            <label>Last Name*</label>
            <input
              name="lastName"
              type="text"
              value={formData.lastName}
              onChange={handleChange}
              required
              className={fieldErrors.lastName ? 'input-error' : ''}
              placeholder="Doe"
            />
            {fieldErrors.lastName && <div className="field-error">{fieldErrors.lastName}</div>}
          </div>

          <div className="form-group">
            <label>Date of Birth*</label>
            <input
              name="dob"
              type="date"
              value={formData.dob}
              onChange={handleChange}
              required
              className={fieldErrors.dob ? 'input-error' : ''}
            />
            {fieldErrors.dob && <div className="field-error">{fieldErrors.dob}</div>}
          </div>

          <div className="form-group">
            <label>Profile Picture</label>
            <input
              name="avatar"
              type="file"
              accept="image/*"
              onChange={handleFileChange}
            />
            {formData.avatar && (
              <div className="avatar-preview">
                <img src={formData.avatar} alt="Preview" />
              </div>
            )}
          </div>

          <div className="form-group">
            <label>Nickname</label>
            <input
              name="nickname"
              type="text"
              value={formData.nickname}
              onChange={handleChange}
              className={fieldErrors.nickname ? 'input-error' : ''}
              placeholder="jdoe"
            />
            {fieldErrors.nickname && <div className="field-error">{fieldErrors.nickname}</div>}
          </div>

          <div className="form-group">
            <label>About Me</label>
            <textarea
              name="aboutMe"
              value={formData.aboutMe}
              onChange={handleChange}
              rows={3}
              className={fieldErrors.aboutMe ? 'input-error' : ''}
              placeholder="A short bio…"
            />
            {fieldErrors.aboutMe && <div className="field-error">{fieldErrors.aboutMe}</div>}
          </div>

          <button type="submit" className="auth-button" disabled={submitting}>
            {submitting ? 'Registering…' : 'Register'}
          </button>
        </form>

        <p className="auth-link">
          Already have an account? <a href="/login">Login here</a>
        </p>
      </div>
    </div>
  );
}
