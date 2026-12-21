import React, { createContext, useContext, useState, useEffect, useCallback } from 'react';
import { fleClient, FLESession } from '../crypto/fleClient';

export interface UserProfile {
  sub: string;
  name: string;
  email: string;
  preferred_username: string;
  roles: string[];
}

interface AuthContextType {
  isAuthenticated: boolean;
  token: string | null;
  user: UserProfile | null;
  fleSession: FLESession | null;
  isLoading: boolean;
  login: (username?: string, password?: string) => Promise<void>;
  logout: () => void;
  refreshToken: () => Promise<string | null>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [token, setToken] = useState<string | null>(null);
  const [user, setUser] = useState<UserProfile | null>(null);
  const [fleSession, setFleSession] = useState<FLESession | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);

  // Perform login and setup FLE session
  const login = async (username = 'gabriel.montoya@demobank.example', password = 'Demo2024!') => {
    setIsLoading(true);
    try {
      // 1. Fetch JWT from Gateway / Keycloak
      const resp = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      });

      if (!resp.ok) {
        throw new Error('Credenciales incorrectas o error en el proveedor de identidad');
      }

      const data = await resp.json();
      setToken(data.access_token);
      setUser(data.user);

      // 2. Initialize in-browser FLE Session (RSA Public Key + Ephemeral AES-256 Key)
      const session = await fleClient.initializeSession('APP-001');
      setFleSession(session);
    } finally {
      setIsLoading(false);
    }
  };

  const logout = () => {
    setToken(null);
    setUser(null);
    setFleSession(null);
  };

  const refreshToken = useCallback(async (): Promise<string | null> => {
    if (!user) return null;
    try {
      const resp = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: user.email, password: 'Demo2024!' }),
      });
      if (resp.ok) {
        const data = await resp.json();
        setToken(data.access_token);
        return data.access_token;
      }
    } catch (e) {
      console.warn('Silent refresh failed:', e);
    }
    return null;
  }, [user]);

  // Check token expiration periodically
  useEffect(() => {
    if (!token) return;

    const interval = setInterval(() => {
      try {
        const parts = token.split('.');
        if (parts.length === 3) {
          const payload = JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
          // If expires in less than 20 seconds, silently refresh
          if (payload.exp && payload.exp * 1000 - Date.now() < 20000) {
            refreshToken();
          }
        }
      } catch (e) {
        // ignore
      }
    }, 10000);

    return () => clearInterval(interval);
  }, [token, refreshToken]);

  return (
    <AuthContext.Provider
      value={{
        isAuthenticated: !!token,
        token,
        user,
        fleSession,
        isLoading,
        login,
        logout,
        refreshToken,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = (): AuthContextType => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
