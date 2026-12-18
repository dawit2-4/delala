'use client';

import { useState, useEffect, createContext, useContext, type ReactNode } from 'react';
import type { User } from '@/types';
import { authApi } from './api';

interface AuthState {
  user: User | null;
  loading: boolean;
  login: (phone: string, password: string) => Promise<User>;
  register: (payload: { fullName: string; phone: string; email?: string; password: string; role?: 'CUSTOMER' | 'BROKER' }) => Promise<User>;
  logout: () => Promise<void>;
  loginWithGoogleCode: (code: string) => Promise<User>;
}

const AuthContext = createContext<AuthState>({
  user: null,
  loading: true,
  login: async () => {
    throw new Error('AuthProvider missing');
  },
  register: async () => {
    throw new Error('AuthProvider missing');
  },
  logout: async () => {
    throw new Error('AuthProvider missing');
  },
  loginWithGoogleCode: async () => {
    throw new Error('AuthProvider missing');
  },
});

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;
    authApi
      .me()
      .then((u) => {
        if (mounted) setUser(u);
      })
      .finally(() => {
        if (mounted) setLoading(false);
      });
    return () => {
      mounted = false;
    };
  }, []);

  return (
    <AuthContext.Provider
      value={{
        user,
        loading,
        login: async (phone, password) => {
          const u = await authApi.login(phone, password);
          setUser(u);
          return u;
        },
        register: async (payload) => {
          const u = await authApi.register(payload);
          setUser(u);
          return u;
        },
        logout: async () => {
          await authApi.logout();
          setUser(null);
        },
        loginWithGoogleCode: async (code) => {
          const u = await authApi.googleExchange(code);
          setUser(u);
          return u;
        },
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}