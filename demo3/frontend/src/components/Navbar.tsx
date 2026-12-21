import React from 'react';
import { useAuth } from '../context/AuthContext';
import { ShieldCheck, LogOut, User, Activity, LayoutDashboard, Users, CreditCard } from 'lucide-react';

interface NavbarProps {
  currentView: 'dashboard' | 'accounts' | 'directory';
  onNavigate: (view: 'dashboard' | 'accounts' | 'directory') => void;
  onOpenInspector: () => void;
}

export const Navbar: React.FC<NavbarProps> = ({ currentView, onNavigate, onOpenInspector }) => {
  const { user, logout, fleSession } = useAuth();

  return (
    <header style={{
      background: 'rgba(8, 19, 43, 0.85)',
      backdropFilter: 'blur(16px)',
      borderBottom: '1px solid var(--border-subtle)',
      position: 'sticky',
      top: 0,
      zIndex: 50,
      padding: '0.85rem 2rem',
    }}>
      <div style={{
        maxWidth: 1300,
        margin: '0 auto',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        flexWrap: 'wrap',
        gap: '1rem',
      }}>
        {/* Brand */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '1.25rem' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem', cursor: 'pointer' }} onClick={() => onNavigate('dashboard')}>
            <div style={{
              background: 'linear-gradient(135deg, var(--demo-blue), var(--demo-blue-light))',
              width: 38,
              height: 38,
              borderRadius: 8,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontWeight: 800,
              fontSize: '0.72rem',
              letterSpacing: '0px',
              color: '#ffffff',
              boxShadow: '0 2px 10px rgba(27, 153, 139, 0.3)',
            }}>
              DEMO
            </div>
            <div>
              <div style={{ fontWeight: 800, fontSize: '1.05rem', letterSpacing: '-0.02em' }}>Demo Bank</div>
              <div style={{ fontSize: '0.72rem', color: 'var(--text-muted)' }}>Portal Corporativo Empresarial</div>
            </div>
          </div>

          {/* Navigation Links */}
          <nav style={{ display: 'flex', gap: '0.5rem', marginLeft: '1.5rem' }}>
            <button
              onClick={() => onNavigate('dashboard')}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '6px',
                padding: '0.45rem 0.9rem',
                borderRadius: 'var(--radius-sm)',
                fontSize: '0.85rem',
                fontWeight: 600,
                color: currentView === 'dashboard' ? '#ffffff' : 'var(--text-secondary)',
                background: currentView === 'dashboard' ? 'var(--demo-blue)' : 'transparent',
                transition: 'all 0.2s ease',
              }}
            >
              <LayoutDashboard size={16} />
              <span>Resumen</span>
            </button>

            <button
              onClick={() => onNavigate('accounts')}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '6px',
                padding: '0.45rem 0.9rem',
                borderRadius: 'var(--radius-sm)',
                fontSize: '0.85rem',
                fontWeight: 600,
                color: currentView === 'accounts' ? '#ffffff' : 'var(--text-secondary)',
                background: currentView === 'accounts' ? 'var(--demo-blue)' : 'transparent',
                transition: 'all 0.2s ease',
              }}
            >
              <CreditCard size={16} />
              <span>Mis Cuentas</span>
            </button>

            <button
              onClick={() => onNavigate('directory')}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '6px',
                padding: '0.45rem 0.9rem',
                borderRadius: 'var(--radius-sm)',
                fontSize: '0.85rem',
                fontWeight: 600,
                color: currentView === 'directory' ? '#ffffff' : 'var(--text-secondary)',
                background: currentView === 'directory' ? 'var(--demo-blue)' : 'transparent',
                transition: 'all 0.2s ease',
              }}
            >
              <Users size={16} />
              <span>Directorio PII (FLE)</span>
            </button>
          </nav>
        </div>

        {/* Right Section: FLE Session Badge + Dev Inspector + User Profile */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
          {fleSession && (
            <div className="security-pill" title="Sesión cifrada con llave simétrica efímera en memoria RAM">
              <ShieldCheck size={14} />
              <span>FLE AES-256-GCM Activo</span>
            </div>
          )}

          {/* Network Inspector Trigger */}
          <button
            onClick={onOpenInspector}
            className="btn-demo-secondary"
            style={{ fontSize: '0.78rem', padding: '0.4rem 0.75rem' }}
            title="Inspeccionar payload cifrado de red en vivo"
          >
            <Activity size={14} color="var(--teal)" />
            <span>Auditor de Red (FLE)</span>
          </button>

          {/* User Profile */}
          <div style={{
            display: 'flex',
            alignItems: 'center',
            gap: '0.6rem',
            background: 'var(--surface-hover)',
            padding: '0.35rem 0.75rem',
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-subtle)',
          }}>
            <div style={{
              width: 28,
              height: 28,
              borderRadius: '50%',
              background: 'var(--demo-blue)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
            }}>
              <User size={15} color="#fff" />
            </div>
            <div style={{ textAlign: 'left' }}>
              <div style={{ fontSize: '0.8rem', fontWeight: 600 }}>{user?.name || 'Usuario Demo Bank'}</div>
              <div style={{ fontSize: '0.68rem', color: 'var(--text-muted)' }}>{user?.roles?.[0] || 'Cliente'}</div>
            </div>
          </div>

          {/* Logout */}
          <button
            onClick={logout}
            style={{
              background: 'transparent',
              color: 'var(--text-muted)',
              padding: '0.4rem',
              borderRadius: 'var(--radius-sm)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              transition: 'color 0.2s',
            }}
            title="Cerrar Sesión"
          >
            <LogOut size={18} />
          </button>
        </div>
      </div>
    </header>
  );
};
