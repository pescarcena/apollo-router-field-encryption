import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import { Wallet, TrendingUp, Lock, Eye, ArrowUpRight, ArrowDownLeft } from 'lucide-react';

interface DashboardProps {
  onNavigate: (view: 'dashboard' | 'accounts' | 'directory') => void;
}

export const Dashboard: React.FC<DashboardProps> = ({ onNavigate }) => {
  const { user, token } = useAuth();
  const [stats, setStats] = useState({
    totalBalancePEN: '148,920.50',
    totalBalanceUSD: '34,180.00',
    activeUsersCount: 3,
    lastEncryptedLatency: 0.15,
  });

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '2rem' }}>
      {/* Welcome Banner */}
      <div className="demo-card" style={{
        background: 'linear-gradient(135deg, rgba(15, 76, 92, 0.4), rgba(13, 26, 58, 0.9))',
        border: '1px solid rgba(27, 153, 139, 0.3)',
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        flexWrap: 'wrap',
        gap: '1.5rem',
      }}>
        <div>
          <div style={{ fontSize: '0.85rem', color: 'var(--demo-orange)', fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Portal Banca Empresa
          </div>
          <h2 style={{ fontSize: '1.75rem', fontWeight: 800, marginTop: '0.25rem' }}>
            Bienvenido, {user?.name || 'Gabriel Montoya'}
          </h2>
          <p style={{ fontSize: '0.9rem', color: 'var(--text-secondary)', marginTop: '0.4rem', maxWidth: 600 }}>
            Sus transacciones y consultas de datos confidenciales están protegidas por Field-Level Encryption (FLE) con aceleración criptográfica de lado cliente.
          </p>
        </div>

        <div style={{ display: 'flex', gap: '0.75rem' }}>
          <button className="btn-demo-primary" onClick={() => onNavigate('directory')}>
            <Eye size={18} />
            <span>Consultar Directorio PII</span>
          </button>
          <button className="btn-demo-secondary" onClick={() => onNavigate('accounts')}>
            <span>Mis Cuentas</span>
          </button>
        </div>
      </div>

      {/* Metrics Row */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '1.25rem' }}>
        {/* Metric 1 */}
        <div className="demo-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--text-muted)', marginBottom: '0.75rem' }}>
            <span style={{ fontSize: '0.8rem', fontWeight: 600, textTransform: 'uppercase' }}>Saldo Total en Soles</span>
            <Wallet size={20} color="var(--demo-orange)" />
          </div>
          <div style={{ fontSize: '1.8rem', fontWeight: 800, color: 'var(--text-primary)' }}>
            S/. {stats.totalBalancePEN}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '0.78rem', color: 'var(--green)', marginTop: '0.5rem' }}>
            <TrendingUp size={14} />
            <span>+3.2% vs. mes anterior</span>
          </div>
        </div>

        {/* Metric 2 */}
        <div className="demo-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--text-muted)', marginBottom: '0.75rem' }}>
            <span style={{ fontSize: '0.8rem', fontWeight: 600, textTransform: 'uppercase' }}>Saldo Total en Dólares</span>
            <Wallet size={20} color="var(--teal)" />
          </div>
          <div style={{ fontSize: '1.8rem', fontWeight: 800, color: 'var(--text-primary)' }}>
            $ {stats.totalBalanceUSD}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '0.78rem', color: 'var(--text-secondary)', marginTop: '0.5rem' }}>
            <span>Tipo de cambio referencial: S/. 3.752</span>
          </div>
        </div>

        {/* Metric 3 */}
        <div className="demo-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--text-muted)', marginBottom: '0.75rem' }}>
            <span style={{ fontSize: '0.8rem', fontWeight: 600, textTransform: 'uppercase' }}>Cifrado de Sesión</span>
            <Lock size={20} color="var(--teal)" />
          </div>
          <div style={{ fontSize: '1.8rem', fontWeight: 800, color: 'var(--teal)' }}>
            AES-256-GCM
          </div>
          <div style={{ fontSize: '0.78rem', color: 'var(--text-muted)', marginTop: '0.5rem' }}>
            Criptografía de grado bancario con llaves efímeras
          </div>
        </div>
      </div>

      {/* Quick Action Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: '1.5rem' }}>
        {/* Left: Recent Activity */}
        <div className="demo-card">
          <h3 style={{ fontSize: '1.1rem', fontWeight: 700, marginBottom: '1rem' }}>
            Movimientos Recientes
          </h3>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
            <div style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '0.75rem 1rem',
              background: 'var(--surface-hover)',
              borderRadius: 'var(--radius-sm)',
              border: '1px solid var(--border-subtle)',
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
                <div style={{ width: 36, height: 36, borderRadius: '50%', background: 'rgba(76, 175, 80, 0.15)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  <ArrowDownLeft size={18} color="var(--green)" />
                </div>
                <div>
                  <div style={{ fontWeight: 600, fontSize: '0.88rem' }}>Abono Proveedor SAC</div>
                  <div style={{ fontSize: '0.72rem', color: 'var(--text-muted)' }}>Cta. Ahorros Soles • Hoy 11:42 AM</div>
                </div>
              </div>
              <div style={{ fontWeight: 700, color: 'var(--green)', fontSize: '0.95rem' }}>
                + S/. 24,500.00
              </div>
            </div>

            <div style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '0.75rem 1rem',
              background: 'var(--surface-hover)',
              borderRadius: 'var(--radius-sm)',
              border: '1px solid var(--border-subtle)',
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
                <div style={{ width: 36, height: 36, borderRadius: '50%', background: 'rgba(255, 82, 82, 0.15)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  <ArrowUpRight size={18} color="var(--red)" />
                </div>
                <div>
                  <div style={{ fontWeight: 600, fontSize: '0.88rem' }}>Pago de Planilla Empresarial</div>
                  <div style={{ fontSize: '0.72rem', color: 'var(--text-muted)' }}>Cta. Corriente Soles • Ayer 16:30 PM</div>
                </div>
              </div>
              <div style={{ fontWeight: 700, color: 'var(--text-primary)', fontSize: '0.95rem' }}>
                - S/. 86,200.00
              </div>
            </div>
          </div>
        </div>

        {/* Right: Security Status Info */}
        <div className="demo-card" style={{ display: 'flex', flexDirection: 'column', justifyContent: 'space-between' }}>
          <div>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 700, marginBottom: '0.75rem' }}>
              Estado Zero-Trust
            </h3>
            <p style={{ fontSize: '0.82rem', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
              Todas las consultas a microservicios en el clúster Kubernetes viajan a través de <strong>Apollo Router</strong> e interceptadas por el <strong>Coprocesador FLE</strong>.
            </p>
          </div>

          <div style={{
            background: 'var(--bg-main)',
            border: '1px solid var(--border-subtle)',
            borderRadius: 'var(--radius-sm)',
            padding: '0.85rem',
            marginTop: '1rem',
            fontSize: '0.78rem',
            color: 'var(--text-muted)',
          }}>
            <div>🔐 <strong>Algoritmo de Sesión:</strong> AES-256-GCM</div>
            <div style={{ marginTop: '0.3rem' }}>🛡️ <strong>Algoritmo de Envoltorio:</strong> RSA-OAEP SHA-256</div>
            <div style={{ marginTop: '0.3rem' }}>🌐 <strong>Ingress Gateway:</strong> Apollo Federation</div>
          </div>
        </div>
      </div>
    </div>
  );
};
