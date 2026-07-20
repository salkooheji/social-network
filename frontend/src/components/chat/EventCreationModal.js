import React, { useState } from 'react';
import './EventCreationModal.css';

const EventCreationModal = ({ isOpen, onClose, onCreate }) => {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [eventTime, setEventTime] = useState('');
  const [error, setError] = useState('');

  if (!isOpen) return null;

  const handleSubmit = () => {
    if (!title.trim()) {
      setError('Title is required');
      return;
    }
    if (!eventTime) {
      setError('Date and time are required');
      return;
    }

    const selectedDate = new Date(eventTime);
    const now = new Date();
    if (selectedDate < now) {
      setError('Event date and time must be in the future');
      return;
    }
    setError('');

    onCreate({
      title: title.trim(),
      description: description.trim(),
      eventTime: selectedDate.toISOString()
    });

    setTitle('');
    setDescription('');
    setEventTime('');
  };

  return (
    <div className="modal-backdrop">
      <div className="event-creation-modal">
        <div className="modal-header">
          <h2>Create New Event</h2>
          <button className="close-button" onClick={onClose}>&times;</button>
        </div>

        <div className="modal-body">
          {error && <div className="error-message">{error}</div>}

          <div className="form-group">
            <label>Title</label>
            <input 
              type="text"
              value={title}
              onChange={e => setTitle(e.target.value)}
              placeholder="Event title"
            />
          </div>

          <div className="form-group">
            <label>Description (optional)</label>
            <textarea 
              value={description}
              onChange={e => setDescription(e.target.value)}
              placeholder="Event description"
            />
          </div>

          <div className="form-group">
            <label>Date & Time</label>
            <input 
              type="datetime-local"
              value={eventTime}
              onChange={e => setEventTime(e.target.value)}
            />
          </div>
        </div>

        <div className="modal-footer">
          <button className="cancel-button" onClick={onClose}>Cancel</button>
          <button className="create-button" onClick={handleSubmit}>Create Event</button>
        </div>
      </div>
    </div>
  );
};

export default EventCreationModal;
