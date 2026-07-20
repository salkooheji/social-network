// App.js
import React, { useState } from 'react';
import { ChatProvider } from './context/ChatContext';
import Chat from './pages/chat/Chat';
import GroupList from './pages/groups/GroupList';
import GroupDetail from './pages/groups/GroupDetail';
import GroupChat from './pages/chat/GroupChat';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import PrivateRoute from './utils/PrivateRoute';
import PublicRoute from './utils/PublicRoute';
import Navbar from './components/ui/Navbar';
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import Feed from './pages/posts/Feed';
import Profile from './pages/users/Profile';
import EditProfile from './pages/users/EditProfile';
import { NotificationProvider } from './context/NotificationContext';
import NotificationsPage from './pages/notifications/NotificationsPage';
import { ErrorProvider } from './context/ErrorContext';
import ErrorMessage from './components/ui/ErrorMessage';
import './App.css';
import './components/notifications/Notifications.css';
import NotFound from './pages/NotFound'; 
import GroupBrowser from './pages/groups/GroupBrowser';
import GroupInvitations from './pages/groups/GroupInvitations';
import CloseFriendsModal from './components/closefriends/CloseFriendsModal';

function App() {
  const [closeFriendsModal, setCloseFriendsModal] = useState({
    isOpen: false,
    onSave: null,
    currentCloseFriends: []
  });

  const openCloseFriendsModal = (onSave, currentCloseFriends = []) => {
    setCloseFriendsModal({
      isOpen: true,
      onSave,
      currentCloseFriends
    });
  };

  const closeCloseFriendsModal = () => {
    setCloseFriendsModal({
      isOpen: false,
      onSave: null,
      currentCloseFriends: []
    });
  };

  const handleSaveCloseFriends = (selectedFriends) => {
    if (closeFriendsModal.onSave) {
      closeFriendsModal.onSave(selectedFriends);
    }
    closeCloseFriendsModal();
  };

  return (
    <Router>
      <AuthProvider>
        <NotificationProvider>
          <ErrorProvider>
            <div className="App">
              <Navbar />
              <main className="content">
                <Routes>
                  {/* Public routes */}
                  <Route element={<PublicRoute />}>
                    <Route path="/login" element={<Login />} />
                    <Route path="/register" element={<Register />} />
                  </Route>
                  
                  {/* Private routes */}
                  <Route element={<PrivateRoute />}>
                    <Route path="/" element={<Feed onOpenCloseFriendsModal={openCloseFriendsModal} />} />
                    <Route path="/profile/:userId?" element={<Profile />} />
                    <Route path="/profile/edit" element={<EditProfile />} />
                    
                    {/* Private Chat routes */}
                    <Route path="/chat/:userId?" 
                      element={
                        <ChatProvider>
                          <Chat />
                        </ChatProvider>
                      }
                    />
                    
                    {/* Group Chat routes */}
                    <Route path="/group-chat/:groupId?" 
                      element={
                        <ChatProvider>
                          <GroupChat />
                        </ChatProvider>
                      }
                    />
                    
                    {/* Group management routes */}
                    <Route path="/groups" element={<GroupList />} />
                    <Route path="/groups/:groupId" element={<GroupDetail />} />
                    <Route path="/groups/browse" element={<GroupBrowser />} />
                    <Route path="/groups/invitations" element={<GroupInvitations />} />
                    <Route path="/notifications" element={<NotificationsPage />} />
                  </Route>
                  
                  {/* Catch-all route for 404 */}
                  <Route path="*" element={<NotFound />} />
                </Routes>
              </main>
              <ErrorMessage />
              
              {/* Global Close Friends Modal */}
              <CloseFriendsModal
                isOpen={closeFriendsModal.isOpen}
                onClose={closeCloseFriendsModal}
                onSave={handleSaveCloseFriends}
                currentCloseFriends={closeFriendsModal.currentCloseFriends}
              />
            </div>
          </ErrorProvider>
        </NotificationProvider>
      </AuthProvider>
    </Router>
  );
}

export default App;