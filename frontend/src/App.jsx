import { BrowserRouter as Router, Routes, Route, useLocation, Navigate } from 'react-router-dom';
import { AnimatePresence } from 'framer-motion';
import { Toaster } from 'react-hot-toast';
import { LogOut } from 'lucide-react';
import Landing from './Landing';
import Home from './Home';
import Detalhes from './Detalhes';
import { getToken, logout } from './api';

function ProtectedRoute({ children }) {
  if (!getToken()) return <Navigate to="/" replace />;
  return (
    <>
      <button
        onClick={logout}
        className="fixed bottom-4 right-4 z-50 flex items-center gap-2 px-4 py-2 rounded-xl bg-black/60 border border-white/10 text-white text-sm backdrop-blur hover:bg-red-600/70 transition-colors"
      >
        <LogOut size={16} /> Sair
      </button>
      {children}
    </>
  );
}

function AnimatedRoutes() {
  const location = useLocation();
  
  return (
    <AnimatePresence mode="wait">
      <Routes location={location} key={location.pathname}>
        <Route path="/" element={<Landing />} />
        <Route path="/dashboard" element={<ProtectedRoute><Home /></ProtectedRoute>} />
        <Route path="/eventos/:id" element={<ProtectedRoute><Detalhes /></ProtectedRoute>} />
      </Routes>
    </AnimatePresence>
  );
}

function App() {
  return (
    <Router>
      <Toaster 
        position="top-right" 
        toastOptions={{
          style: {
            background: 'rgba(0, 0, 0, 0.8)',
            color: '#fff',
            backdropFilter: 'blur(10px)',
            border: '1px solid rgba(255, 255, 255, 0.1)'
          }
        }}
      />
      <AnimatedRoutes />
    </Router>
  );
}

export default App;
