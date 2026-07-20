import React, { createContext, useContext, useState } from 'react';

const ErrorContext = createContext();

export function ErrorProvider({ children }) {
  const [error, setError] = useState(null);

  const showError = (message) => setError(message);
  const clearError = () => setError(null);

  return (
    <ErrorContext.Provider value={{ error, showError, clearError }}>
      {children}
      {error && (
        <div style={{
          position: 'fixed',
          top: 0,
          width: '100%',
          backgroundColor: 'rgba(220, 53, 69, 0.9)', // Bootstrap danger red
          color: 'red',
          padding: '10px',
          textAlign: 'center',
          zIndex: 1000,
          fontWeight: 'bold',
          fontSize: '1rem',
        }}>
          {error}
          <button 
            onClick={clearError} 
            style={{
              marginLeft: '15px',
              background: 'none',
              border: 'none',
              color: 'red',
              fontWeight: 'bold',
              fontSize: '1.2rem',
              cursor: 'pointer',
            }}
            aria-label="Close error"
          >
            &times;
          </button>
        </div>
      )}
    </ErrorContext.Provider>
  );
}

export const useError = () => useContext(ErrorContext);
