// src/components/Layout.jsx
import React, { useState } from 'react';
import { Outlet, Link, useNavigate, useLocation } from 'react-router-dom';

export default function Layout() {
  const [isSidebarExpanded, setIsSidebarExpanded] = useState(true);
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = () => {
    localStorage.removeItem('token');
    navigate('/login');
  };

  const menus = [
    { path: '/dashboard', name: 'Dashboard', icon: '🏠' },
    { path: '/salesorders', name: 'Sales Orders', icon: '🛒' },
    { path: '/categories', name: 'Categories management', icon: '📁' },
    { path: '/products', name: 'Product management', icon: '📦' },
  ];

  return (
    <div className="flex h-screen bg-slate-50 overflow-hidden">
      <aside
        className={`bg-slate-800 text-white transition-all duration-300 ease-in-out flex flex-col ${
          isSidebarExpanded ? 'w-64' : 'w-20'
        }`}
      >
        <div className="h-16 flex items-center justify-between px-4 border-b border-slate-700">
          <span
            className={`font-bold text-lg whitespace-nowrap overflow-hidden transition-all duration-300 ${
              isSidebarExpanded ? 'opacity-100 w-auto' : 'opacity-0 w-0 hidden'
            }`}
          >
            ERP System
          </span>
          <button
            onClick={() => setIsSidebarExpanded(!isSidebarExpanded)}
            className="p-1.5 bg-slate-700 hover:bg-slate-600 rounded-lg focus:outline-none transition-colors shrink-0 mx-auto"
            title="Toggle Sidebar"
          >
            {isSidebarExpanded ? '<' : '>'}
          </button>
        </div>

        <nav className="flex-1 py-4 flex flex-col gap-2 px-3">
          {menus.map((menu) => {
            const isActive = location.pathname.startsWith(menu.path);
            return (
              <Link
                key={menu.path}
                to={menu.path}
                className={`flex items-center p-3 rounded-lg transition-colors whitespace-nowrap overflow-hidden ${
                  isActive ? 'bg-blue-600 text-white' : 'hover:bg-slate-700 text-slate-300'
                } ${!isSidebarExpanded && 'justify-center'}`}
              >
                <span className="text-xl">{menu.icon}</span>
                <span
                  className={`ml-3 transition-all duration-300 ${
                    isSidebarExpanded ? 'opacity-100 block' : 'opacity-0 hidden'
                  }`}
                >
                  {menu.name}
                </span>
              </Link>
            );
          })}
        </nav>
      </aside>

      <div className="flex-1 flex flex-col min-w-0">
        <header className="h-16 bg-white border-b border-slate-200 flex items-center justify-between px-8 z-10 shadow-sm">
          <h2 className="text-xl font-semibold text-slate-800">
            {menus.find((m) => location.pathname.startsWith(m.path))?.name || 'Manage backend'}
          </h2>
          <div className="flex items-center gap-4">
            <span className="text-sm text-slate-500 bg-slate-100 px-3 py-1 rounded-full">
              Admin logined
            </span>
            <button
              onClick={handleLogout}
              className="text-sm font-medium text-red-600 hover:text-red-700 transition"
            >
              Logout
            </button>
          </div>
        </header>

        <main className="flex-1 p-8 overflow-auto">
          <Outlet />
        </main>
      </div>
    </div>
  );
}