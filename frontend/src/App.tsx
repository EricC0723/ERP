import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Toaster } from 'react-hot-toast';
import Login from './pages/Login';
import Layout from './components/Layout';
import Products from './pages/Products';
import Categories from './pages/Categories';

function Dashboard() {
  return (
    <div className="bg-white p-6 rounded-xl shadow-sm border border-slate-100">
      <h1 className="text-2xl font-bold text-slate-800">welcome</h1>
      <p className="text-slate-500 mt-2">left sidebar</p>
    </div>
  );
}

function App() {
  return (
    <BrowserRouter>
        <Toaster 
          position="top-center"
          toastOptions={{
            duration: 3000,
            style: {
              background: '#334155',
              color: '#fff',
            },
            success: {
              style: { background: '#16a34a' },
            },
            error: {
              style: { background: '#dc2626' },
            },
          }}
        />
      <Routes>
        <Route path="/login" element={<Login />} />
        
        <Route element={<Layout />}>
          <Route path="/dashboard" element={<Dashboard />} />
          <Route path="/products" element={<Products />} />
          <Route path="/categories" element={<Categories />} />
        </Route>

        <Route path="/" element={<Navigate to="/login" replace />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;