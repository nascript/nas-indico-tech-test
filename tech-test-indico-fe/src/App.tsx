/**
 * Main App Component
 * Root component that sets up routing
 */

import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import UsersPage from './pages/UsersPage';

/**
 * App component - Root application component
 * 
 * @returns JSX element
 */
function App(): React.ReactElement {
  return (
    <Routes>
      <Route path="/users" element={<UsersPage />} />
      <Route path="/" element={<Navigate to="/users" replace />} />
    </Routes>
  );
}

export default App;
