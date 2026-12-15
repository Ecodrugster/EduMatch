import React, { useState } from 'react';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { useTheme } from '../context/ThemeContext';
import { NotificationBell } from './NotificationBell';
import { Sun, Moon, Menu, X } from 'lucide-react';

const ROLE_LABELS: Record<string, string> = {
  student: 'Студент',
  author: 'Автор',
  curator: 'Куратор',
  admin: 'Админ',
};

export const Header: React.FC = () => {
  const { logout, userId, userRole } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const { theme, toggleTheme } = useTheme();
  const [mobileOpen, setMobileOpen] = useState(false);

  const handleLogout = () => {
    setMobileOpen(false);
    logout();
    navigate('/login');
  };

  if (!userId) return null;

  const isActive = (path: string) => location.pathname === path;
  const isCurator = userRole === 'curator' || userRole === 'admin';

  const navLinks = [
    { to: '/projects', label: 'Общий Дашборд' },
    { to: '/my-projects', label: 'Мои Проекты' },
    { to: '/profile', label: 'Мой Профиль' },
    ...(isCurator ? [{ to: '/curator', label: 'Кабинет куратора' }] : []),
  ];

  return (
    <header className="bg-white/85 dark:bg-slate-900/90 border-b border-slate-200/50 dark:border-slate-800/80 px-4 py-3 sticky top-0 z-50 backdrop-blur-md shadow-sm transition-all duration-300">
      <div className="max-w-6xl mx-auto flex justify-between items-center gap-3">
        <div className="flex items-center gap-2.5">
          <Link
            to="/projects"
            className="text-xl sm:text-2xl font-bold bg-gradient-to-r from-cyan-500 to-blue-500 bg-clip-text text-transparent no-underline hover:opacity-90 transition-opacity tracking-tight"
          >
            EduMatch
          </Link>
          {userRole && (
            <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-cyan-500/10 text-cyan-700 dark:text-cyan-300 border border-cyan-500/20">
              {ROLE_LABELS[userRole] || userRole}
            </span>
          )}
        </div>

        {/* Desktop Nav */}
        <nav className="hidden md:flex items-center gap-5">
          {navLinks.map(item => (
            <Link
              key={item.to}
              to={item.to}
              className={`font-semibold no-underline transition-all duration-300 text-sm relative py-1 ${
                isActive(item.to)
                  ? 'text-cyan-600 dark:text-cyan-400'
                  : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100'
              }`}
            >
              {item.label}
              {isActive(item.to) && (
                <span className="absolute bottom-0 left-0 w-full h-0.5 bg-cyan-500 rounded-full" />
              )}
            </Link>
          ))}

          <div className="w-px h-6 bg-slate-200 dark:bg-slate-800" />

          <NotificationBell />

          <button
            onClick={toggleTheme}
            className="flex items-center gap-1.5 text-slate-600 dark:text-slate-400 hover:text-slate-950 dark:hover:text-slate-100 cursor-pointer px-3 py-1.5 rounded-full border border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-900 text-xs font-semibold transition-all"
          >
            {theme === 'dark' ? (
              <Sun size={14} className="text-amber-500" />
            ) : (
              <Moon size={14} className="text-indigo-500 dark:text-indigo-400" />
            )}
            <span>{theme === 'dark' ? 'Светлая' : 'Темная'}</span>
          </button>

          <button
            onClick={handleLogout}
            className="bg-transparent border border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-400 px-3.5 py-1.5 rounded-full text-xs font-bold hover:border-red-500 hover:text-red-500 hover:bg-red-50/50 dark:hover:bg-red-950/20 transition-all cursor-pointer"
          >
            Выйти
          </button>
        </nav>

        {/* Mobile Controls */}
        <div className="flex md:hidden items-center gap-2">
          <NotificationBell />
          <button
            onClick={toggleTheme}
            aria-label="Сменить тему"
            className="p-2 rounded-lg border border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-300 bg-transparent cursor-pointer"
          >
            {theme === 'dark' ? <Sun size={16} className="text-amber-500" /> : <Moon size={16} className="text-indigo-500" />}
          </button>
          <button
            onClick={() => setMobileOpen(v => !v)}
            aria-label="Открыть меню"
            className="p-2 rounded-lg border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-200 bg-transparent cursor-pointer"
          >
            {mobileOpen ? <X size={18} /> : <Menu size={18} />}
          </button>
        </div>
      </div>

      {/* Mobile Dropdown Nav */}
      {mobileOpen && (
        <div className="md:hidden mt-3 pt-3 border-t border-slate-200 dark:border-slate-800 flex flex-col gap-2">
          {navLinks.map(item => (
            <Link
              key={item.to}
              to={item.to}
              onClick={() => setMobileOpen(false)}
              className={`px-3 py-2 rounded-xl text-sm font-semibold no-underline ${
                isActive(item.to)
                  ? 'bg-cyan-500/10 text-cyan-600 dark:text-cyan-400'
                  : 'text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800'
              }`}
            >
              {item.label}
            </Link>
          ))}
          <button
            onClick={handleLogout}
            className="mt-1 text-left px-3 py-2 rounded-xl text-sm font-bold text-rose-600 dark:text-rose-400 bg-rose-50/60 dark:bg-rose-950/20 border-none cursor-pointer"
          >
            Выйти из аккаунта
          </button>
        </div>
      )}
    </header>
  );
};
