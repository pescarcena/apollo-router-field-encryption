import React, { useState } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { Navbar } from './components/Navbar';
import { Login } from './components/Login';
import { Dashboard } from './components/Dashboard';
import { AccountsView } from './components/AccountsView';
import { UsersDirectory } from './components/UsersDirectory';
import { NetworkInspectorDrawer } from './components/NetworkInspectorDrawer';

const AppContent: React.FC = () => {
  const { isAuthenticated } = useAuth();
  const [currentView, setCurrentView] = useState<'dashboard' | 'accounts' | 'directory'>('dashboard');
  const [isInspectorOpen, setIsInspectorOpen] = useState(false);

  if (!isAuthenticated) {
    return <Login />;
  }

  return (
    <div className="app-container">
      <Navbar
        currentView={currentView}
        onNavigate={setCurrentView}
        onOpenInspector={() => setIsInspectorOpen(true)}
      />

      <main className="main-content">
        {currentView === 'dashboard' && <Dashboard onNavigate={setCurrentView} />}
        {currentView === 'accounts' && <AccountsView />}
        {currentView === 'directory' && <UsersDirectory />}
      </main>

      <footer style={{
        textAlign: 'center',
        padding: '2rem 1rem',
        borderTop: '1px solid var(--border-subtle)',
        fontSize: '0.78rem',
        color: 'var(--text-muted)',
        background: 'rgba(8, 19, 43, 0.4)',
      }}>
        <p>Demo Bank — Zero-Trust Architecture Portal</p>
        <p style={{ marginTop: '0.25rem' }}>Apollo Router Federation + Go Coprocessor + Native Web Crypto API (AES-256-GCM + RSA-OAEP)</p>
      </footer>

      <NetworkInspectorDrawer
        isOpen={isInspectorOpen}
        onClose={() => setIsInspectorOpen(false)}
      />
    </div>
  );
};

export const App: React.FC = () => {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
};

export default App;
