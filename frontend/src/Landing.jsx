import { useState } from 'react';
import { useNavigate, Navigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { ShieldCheck, Sparkles, Database, Loader2 } from 'lucide-react';
import toast from 'react-hot-toast';
import { API_URL, getToken, setToken } from './api';

function Landing() {
  const navigate = useNavigate();
  const [form, setForm] = useState({ usuario: '', senha: '' });
  const [loading, setLoading] = useState(false);

  if (getToken()) return <Navigate to="/dashboard" replace />;

  const handleLogin = async (e) => {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await fetch(`${API_URL}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(form)
      });
      const json = await res.json().catch(() => ({}));
      if (!res.ok || !json.token) throw new Error(json.erro || 'Falha no login');
      setToken(json.token);
      navigate('/dashboard');
    } catch (err) {
      toast.error(err.message);
    } finally {
      setLoading(false);
    }
  };

  const inputClass = "w-full px-4 py-3 rounded-xl bg-black/40 border border-white/10 text-white placeholder-gray-400 focus:outline-none focus:border-cyan-400";

  return (
    <div className="min-h-screen flex items-center justify-center font-sans overflow-hidden py-10 px-4 relative">
      <div className="absolute top-[-10%] left-[-10%] w-[500px] h-[500px] bg-blue-600 opacity-20 rounded-full blur-[100px] pointer-events-none"></div>
      <div className="absolute bottom-[-10%] right-[-10%] w-[500px] h-[500px] bg-cyan-600 opacity-20 rounded-full blur-[100px] pointer-events-none"></div>

      <motion.div 
        initial={{ opacity: 0, scale: 0.9, y: 30 }}
        animate={{ opacity: 1, scale: 1, y: 0 }}
        transition={{ duration: 0.8, ease: "easeOut" }}
        className="w-full max-w-3xl backdrop-blur-2xl bg-glass border border-glassBorder rounded-3xl p-10 md:p-16 shadow-2xl relative z-10 text-center card-refraction"
      >
        <motion.div 
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.3 }}
          className="mx-auto w-24 h-24 mb-8 bg-gradient-to-tr from-cyan-400 to-blue-600 rounded-3xl p-[2px] shadow-lg shadow-cyan-500/30"
        >
          <div className="w-full h-full bg-black bg-opacity-80 rounded-3xl flex items-center justify-center">
            <Sparkles className="text-cyan-400 w-10 h-10" />
          </div>
        </motion.div>

        <h1 className="text-5xl md:text-7xl font-extrabold text-transparent bg-clip-text bg-gradient-to-r from-blue-200 to-cyan-300 drop-shadow-sm mb-6 tracking-tight">
          Sistema ListaVip
        </h1>

        <p className="text-xl md:text-2xl text-gray-300 mb-12 font-light leading-relaxed max-w-2xl mx-auto">
          Gerenciamento inteligente de convidados com tecnologia de ponta em <br/>
          <span className="font-semibold text-cyan-200 flex items-center justify-center gap-2 mt-2">
            <Database size={20} /> Go, Gorm & React
          </span>
        </p>

        <form onSubmit={handleLogin} className="max-w-sm mx-auto flex flex-col gap-4 text-left">
          <input
            type="text"
            autoComplete="username"
            placeholder="Usuário"
            required
            value={form.usuario}
            onChange={e => setForm(prev => ({ ...prev, usuario: e.target.value }))}
            className={inputClass}
          />
          <input
            type="password"
            autoComplete="current-password"
            placeholder="Senha"
            required
            value={form.senha}
            onChange={e => setForm(prev => ({ ...prev, senha: e.target.value }))}
            className={inputClass}
          />
          <motion.button
            type="submit"
            disabled={loading}
            whileHover={{ scale: 1.03 }}
            whileTap={{ scale: 0.97 }}
            className="flex items-center justify-center gap-3 px-8 py-4 bg-gradient-to-r from-cyan-500 to-blue-600 rounded-2xl text-white font-bold text-lg shadow-lg shadow-cyan-500/25 hover:shadow-cyan-500/50 transition-all duration-300 group disabled:opacity-60"
          >
            {loading
              ? <Loader2 className="w-6 h-6 animate-spin" />
              : <ShieldCheck className="w-6 h-6 group-hover:text-cyan-200 transition-colors" />}
            Entrar
          </motion.button>
        </form>
      </motion.div>
    </div>
  );
}

export default Landing;
