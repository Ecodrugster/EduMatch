import React, { createContext, useContext, useState, ReactNode, useEffect } from 'react';
import axiosInstance from '../api/axios';
import { jwtDecode } from 'jwt-decode';
import { UserRole } from '../types';

type AccessTokenPayload = {
  user_id: number;
  role?: UserRole;
  exp: number;
  iat: number;
};

interface AuthContextProps {
  accessToken: string | null;
  userId: number | null;
  userRole: UserRole | null;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  isInitializing: boolean;
}

const AuthContext = createContext<AuthContextProps | undefined>(undefined);

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [userId, setUserId] = useState<number | null>(null);
  const [userRole, setUserRole] = useState<UserRole | null>(null);
  const [isInitializing, setIsInitializing] = useState(true);

  const applyToken = (token: string | null) => {
    if (token) {
      axiosInstance.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      try {
        const payload = jwtDecode<AccessTokenPayload>(token);
        setUserId(payload.user_id);
        setUserRole(payload.role || 'student');
      } catch {
        setUserId(null);
        setUserRole(null);
      }
      setAccessToken(token);
    } else {
      delete axiosInstance.defaults.headers.common['Authorization'];
      setAccessToken(null);
      setUserId(null);
      setUserRole(null);
    }
  };

  // attempt silent refresh on mount
  useEffect(() => {
    const rToken = localStorage.getItem('refresh_token');
    if (!rToken) {
      setIsInitializing(false);
      return;
    }
    axiosInstance.post('/auth/refresh', { refresh_token: rToken })
      .then(res => {
        applyToken(res.data.access_token);
      })
      .catch(() => {
        applyToken(null);
        localStorage.removeItem('refresh_token');
      })
      .finally(() => {
        setIsInitializing(false);
      });
  }, []);

  const login = async (email: string, password: string) => {
    const response = await axiosInstance.post('/auth/login', { email, password });
    applyToken(response.data.access_token);
    localStorage.setItem('refresh_token', response.data.refresh_token);
  };

  const logout = () => {
    applyToken(null);
    localStorage.removeItem('refresh_token');
    axiosInstance.post('/auth/logout').catch(() => {});
  };

  // attach interceptor to include access token and handle refresh
  useEffect(() => {
    const requestInterceptor = axiosInstance.interceptors.request.use(config => {
      if (accessToken && config.headers) {
        config.headers.set('Authorization', `Bearer ${accessToken}`);
      }
      return config;
    });

    const responseInterceptor = axiosInstance.interceptors.response.use(
      res => res,
      async err => {
        if (err.response?.status === 401 && accessToken) {
          const rToken = localStorage.getItem('refresh_token');
          if (!rToken) {
            logout();
            return Promise.reject(err);
          }
          try {
            const refreshRes = await axiosInstance.post('/auth/refresh', { refresh_token: rToken });
            const newAccess = refreshRes.data.access_token;
            applyToken(newAccess);
            if (err.config.headers) {
              err.config.headers.set('Authorization', `Bearer ${newAccess}`);
            }
            return axiosInstance.request(err.config);
          } catch (e) {
            logout();
            return Promise.reject(e);
          }
        }
        return Promise.reject(err);
      }
    );

    return () => {
      axiosInstance.interceptors.request.eject(requestInterceptor);
      axiosInstance.interceptors.response.eject(responseInterceptor);
    };
  }, [accessToken]);

  return (
    <AuthContext.Provider value={{ accessToken, userId, userRole, login, logout, isInitializing }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
};
