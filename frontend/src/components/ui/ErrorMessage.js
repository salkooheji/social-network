import React from 'react';
import { useError } from '../../context/ErrorContext';

const ErrorMessage = () => {
  const { error, clearError } = useError();

  if (!error) return null;

  return (
    <div
      style={{
        position: 'fixed',
        top: '10px',
        right: '10px',
        backgroundColor: '#f44336',
        color: 'red',
        padding: '12px 20px',
        borderRadius: '5px',
        zIndex: 1000,
        cursor: 'pointer',
      }}
      onClick={clearError}
      role="alert"
    >
      {typeof error === 'string' ? error : JSON.stringify(error)}
    </div>
  );
};

export default ErrorMessage;
