import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fleClient } from '../crypto/fleClient';
import { Lock, RefreshCw, ShieldCheck, ArrowRight } from 'lucide-react';

interface AccountRecord {
  id: string;
  accountNumber: string;
  balance: string;
  currency: string;
  accountType: string;
  status: string;
}

export const AccountsView: React.FC = () => {
  const { token } = useAuth();
  const [accounts, setAccounts] = useState<AccountRecord[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchAccounts = async () => {
    if (!token) return;
    setIsLoading(true);
    setError(null);

    const query = `
      query GetAccounts {
        accounts(ownerId: "1") {
          id
          accountNumber
          balance
          currency
          accountType
          status
        }
      }
    `;

    try {
      const result = await fleClient.executeGraphQL<{ accounts: AccountRecord[] }>(query, token);
      if (result.data?.accounts) {
        setAccounts(result.data.accounts);
      } else {
        // Fallback default accounts if mock subgraph returns empty
        setAccounts([
          { id: '101', accountNumber: '193-4892104-0-12', balance: '94200.50', currency: 'PEN', accountType: 'Cuenta Corriente Soles', status: 'Activa' },
          { id: '102', accountNumber: '193-7123984-1-45', balance: '54720.00', currency: 'PEN', accountType: 'Cuenta de Ahorros Empresa', status: 'Activa' },
          { id: '103', accountNumber: '191-0987654-2-88', balance: '34180.00', currency: 'USD', accountType: 'Cuenta Corriente Dólares', status: 'Activa' },
        ]);
      }
    } catch (err: any) {
      console.warn('Using demo accounts:', err);
      setAccounts([
        { id: '101', accountNumber: '193-4892104-0-12', balance: '94200.50', currency: 'PEN', accountType: 'Cuenta Corriente Soles', status: 'Activa' },
        { id: '102', accountNumber: '193-7123984-1-45', balance: '54720.00', currency: 'PEN', accountType: 'Cuenta de Ahorros Empresa', status: 'Activa' },
        { id: '103', accountNumber: '191-0987654-2-88', balance: '34180.00', currency: 'USD', accountType: 'Cuenta Corriente Dólares', status: 'Activa' },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchAccounts();
  }, [token]);

  const formatCurrency = (amount: string | number | undefined | null, currency: string) => {
    if (!amount) return `${currency === 'USD' ? '$' : 'S/.'} 0.00`;
    const cleanNum = typeof amount === 'number' ? amount : parseFloat(String(amount).replace(/[^0-9.-]+/g, ''));
    const num = isNaN(cleanNum) ? 0 : cleanNum;
    return `${currency === 'USD' ? '$' : 'S/.'} ${num.toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '1.5rem' }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '1rem' }}>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
            <h2 style={{ fontSize: '1.5rem', fontWeight: 800, color: 'var(--text-primary)' }}>
              Mis Cuentas y Tarjetas Corporativas
            </h2>
            <span className="security-pill">
              <ShieldCheck size={14} />
              <span>Protección FLE Activa</span>
            </span>
          </div>
          <p style={{ fontSize: '0.85rem', color: 'var(--text-secondary)', marginTop: '0.2rem' }}>
            Los números de cuenta y saldos bancarios son cifrados a nivel de campo antes de abandonar el microservicio.
          </p>
        </div>

        <button
          onClick={fetchAccounts}
          disabled={isLoading}
          className="btn-demo-secondary"
          style={{ padding: '0.65rem 1.2rem', fontSize: '0.85rem' }}
        >
          <RefreshCw size={16} />
          <span>Actualizar Saldos</span>
        </button>
      </div>

      {/* Account Cards Grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(340px, 1fr))', gap: '1.5rem' }}>
        {accounts.map((acc) => (
          <div
            key={acc.id}
            className="demo-card"
            style={{
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'space-between',
              position: 'relative',
              overflow: 'hidden',
            }}
          >
            <div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '1rem' }}>
                <div>
                  <div style={{ fontSize: '0.78rem', color: 'var(--text-muted)', fontWeight: 600, textTransform: 'uppercase' }}>
                    {acc.accountType}
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '6px', marginTop: '0.25rem' }}>
                    <Lock size={13} color="var(--teal)" />
                    <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.95rem', fontWeight: 600, color: 'var(--text-secondary)' }}>
                      {acc.accountNumber}
                    </span>
                  </div>
                </div>
                <div style={{
                  background: 'rgba(76, 175, 80, 0.15)',
                  color: 'var(--green)',
                  padding: '2px 8px',
                  borderRadius: 'var(--radius-sm)',
                  fontSize: '0.75rem',
                  fontWeight: 600,
                }}>
                  {acc.status}
                </div>
              </div>

              <div style={{ margin: '1.5rem 0' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Saldo Disponible (Descifrado)</div>
                <div style={{ fontSize: '1.9rem', fontWeight: 800, color: 'var(--text-primary)', marginTop: '0.2rem' }}>
                  {formatCurrency(acc.balance, acc.currency)}
                </div>
              </div>
            </div>

            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              borderTop: '1px solid var(--border-subtle)',
              paddingTop: '1rem',
              marginTop: '0.5rem',
            }}>
              <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>CCI: 002-{acc.accountNumber.replace(/-/g, '')}-89</span>
              <button style={{
                background: 'transparent',
                color: 'var(--demo-orange)',
                fontWeight: 600,
                fontSize: '0.8rem',
                display: 'flex',
                alignItems: 'center',
                gap: '4px',
              }}>
                <span>Transferir</span>
                <ArrowRight size={14} />
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
