import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import { ShieldCheck, Lock, User, ArrowRight } from 'lucide-react';

export const Login: React.FC = () => {
  const { login, isLoading } = useAuth();
  const [username, setUsername] = useState('gabriel.montoya@demobank.example');
  const [password, setPassword] = useState('Demo2024!');
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      await login(username, password);
    } catch (err: any) {
      setError(err.message || 'Error al iniciar sesión');
    }
  };

  const handleSelectPreset = (userEmail: string) => {
    setUsername(userEmail);
    setPassword('Demo2024!');
  };

  return (
    <div style={{
      minHeight: '100vh',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      padding: '2rem 1rem',
      background: 'radial-gradient(circle at 50% 30%, rgba(15, 76, 92, 0.25) 0%, rgba(7, 13, 30, 0.95) 70%)',
    }}>
      <div style={{
        width: '100%',
        maxWidth: 460,
        background: 'var(--surface-card)',
        border: '1px solid var(--border-subtle)',
        borderRadius: 'var(--radius-lg)',
        padding: '2.5rem 2rem',
        boxShadow: '0 20px 50px rgba(0, 0, 0, 0.6)',
        backdropFilter: 'blur(20px)',
      }}>
        {/* Header / Brand */}
        <div style={{ textAlign: 'center', marginBottom: '2rem' }}>
          <div style={{
            display: 'inline-flex',
            alignItems: 'center',
            justifyContent: 'center',
            width: 56,
            height: 56,
            borderRadius: 14,
            background: 'linear-gradient(135deg, var(--demo-blue), var(--demo-blue-light))',
            color: '#fff',
            fontWeight: 800,
            fontSize: '1.05rem',
            letterSpacing: '0.5px',
            marginBottom: '1rem',
            boxShadow: '0 6px 20px rgba(27, 153, 139, 0.4)',
          }}>
            DEMO
          </div>
          <h1 style={{ fontSize: '1.5rem', fontWeight: 800, color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
            Demo Bank
          </h1>
          <p style={{ fontSize: '0.85rem', color: 'var(--text-secondary)', marginTop: '0.25rem' }}>
            Acceso Seguro al Portal Corporativo Empresarial
          </p>
        </div>

        {/* Security Banner */}
        <div style={{
          display: 'flex',
          alignItems: 'center',
          gap: '0.75rem',
          background: 'var(--teal-dim)',
          border: '1px solid rgba(0, 212, 178, 0.3)',
          padding: '0.75rem 1rem',
          borderRadius: 'var(--radius-md)',
          marginBottom: '1.5rem',
        }}>
          <ShieldCheck size={20} color="var(--teal)" style={{ flexShrink: 0 }} />
          <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', lineHeight: 1.4 }}>
            <strong style={{ color: 'var(--teal)' }}>Conexión Zero-Trust:</strong> Su sesión generará una llave efímera AES-256 cifrada con RSA-OAEP.
          </div>
        </div>

        {error && (
          <div style={{
            background: 'rgba(255, 82, 82, 0.15)',
            border: '1px solid var(--red)',
            color: '#ff8a80',
            padding: '0.75rem',
            borderRadius: 'var(--radius-sm)',
            fontSize: '0.8rem',
            marginBottom: '1.25rem',
            textAlign: 'center',
          }}>
            {error}
          </div>
        )}

        {/* Login Form */}
        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '1.25rem' }}>
          <div>
            <label style={{ display: 'block', fontSize: '0.8rem', fontWeight: 600, color: 'var(--text-secondary)', marginBottom: '0.4rem' }}>
              Correo Corporativo / Usuario
            </label>
            <div style={{
              display: 'flex',
              alignItems: 'center',
              background: 'var(--bg-main)',
              border: '1px solid var(--border-subtle)',
              borderRadius: 'var(--radius-md)',
              padding: '0.65rem 0.9rem',
              gap: '0.6rem',
            }}>
              <User size={16} color="var(--text-muted)" />
              <input
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="usuario@demobank.example"
                required
                style={{
                  background: 'transparent',
                  border: 'none',
                  color: 'var(--text-primary)',
                  fontSize: '0.9rem',
                  width: '100%',
                }}
              />
            </div>
          </div>

          <div>
            <label style={{ display: 'block', fontSize: '0.8rem', fontWeight: 600, color: 'var(--text-secondary)', marginBottom: '0.4rem' }}>
              Contraseña de Banca
            </label>
            <div style={{
              display: 'flex',
              alignItems: 'center',
              background: 'var(--bg-main)',
              border: '1px solid var(--border-subtle)',
              borderRadius: 'var(--radius-md)',
              padding: '0.65rem 0.9rem',
              gap: '0.6rem',
            }}>
              <Lock size={16} color="var(--text-muted)" />
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                required
                style={{
                  background: 'transparent',
                  border: 'none',
                  color: 'var(--text-primary)',
                  fontSize: '0.9rem',
                  width: '100%',
                }}
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={isLoading}
            className="btn-demo-primary"
            style={{ width: '100%', padding: '0.85rem', marginTop: '0.5rem' }}
          >
            {isLoading ? (
              <span>⏳ Estableciendo Sesión Segura...</span>
            ) : (
              <>
                <span>Ingresar a Banca por Internet</span>
                <ArrowRight size={18} />
              </>
            )}
          </button>
        </form>

        {/* Quick Demo Preset Personas */}
        <div style={{ marginTop: '2rem', borderTop: '1px solid var(--border-subtle)', paddingTop: '1.25rem' }}>
          <div style={{ fontSize: '0.72rem', fontWeight: 600, textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: '0.6rem', letterSpacing: '0.5px' }}>
            Acceso Rápido de Demostración:
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.5rem' }}>
            <button
              type="button"
              onClick={() => handleSelectPreset('gabriel.montoya@demobank.example')}
              style={{
                background: 'var(--surface-hover)',
                border: '1px solid var(--border-subtle)',
                borderRadius: 'var(--radius-sm)',
                padding: '0.5rem 0.6rem',
                textAlign: 'left',
                color: 'var(--text-secondary)',
                fontSize: '0.75rem',
              }}
            >
              <div style={{ fontWeight: 600, color: 'var(--text-primary)' }}>Gabriel Montoya</div>
              <div style={{ fontSize: '0.65rem', color: 'var(--text-muted)' }}>Arquitecto / Lead</div>
            </button>

            <button
              type="button"
              onClick={() => handleSelectPreset('rcaceres@demobank.example')}
              style={{
                background: 'var(--surface-hover)',
                border: '1px solid var(--border-subtle)',
                borderRadius: 'var(--radius-sm)',
                padding: '0.5rem 0.6rem',
                textAlign: 'left',
                color: 'var(--text-secondary)',
                fontSize: '0.75rem',
              }}
            >
              <div style={{ fontWeight: 600, color: 'var(--text-primary)' }}>Renata Cáceres</div>
              <div style={{ fontSize: '0.65rem', color: 'var(--text-muted)' }}>Admin / Seguridad</div>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
