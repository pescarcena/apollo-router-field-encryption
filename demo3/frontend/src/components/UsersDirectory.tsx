import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fleClient } from '../crypto/fleClient';
import { RefreshCw, ShieldCheck, Search, Lock } from 'lucide-react';

interface UserRecord {
  id: string;
  name: string;
  email: string;
  salary: string;
  ssn: string;
  department: string;
  phone?: string;
}

export const UsersDirectory: React.FC = () => {
  const { token } = useAuth();
  const [users, setUsers] = useState<UserRecord[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [latencyMs, setLatencyMs] = useState<number | null>(null);

  const fetchUsers = async () => {
    if (!token) return;
    setIsLoading(true);
    setError(null);

    const query = `
      query GetUsersDirectory {
        users(limit: 10) {
          id
          name
          email
          salary
          ssn
          department
        }
      }
    `;

    try {
      const result = await fleClient.executeGraphQL<{ users: UserRecord[] }>(query, token);
      if (result.data?.users) {
        setUsers(result.data.users);
        setLatencyMs(result.latencyMs);
      } else {
        throw new Error('Respuesta vacía o error en la federación GraphQL');
      }
    } catch (err: any) {
      console.error(err);
      setError(err.message || 'Error al consultar directorio');
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchUsers();
  }, [token]);

  const filteredUsers = users.filter((u) =>
    u.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    u.email.toLowerCase().includes(searchTerm.toLowerCase()) ||
    u.department.toLowerCase().includes(searchTerm.toLowerCase())
  );

  const formatSalary = (val: string | number | undefined | null) => {
    if (!val) return 'S/. 0.00';
    const str = String(val);
    const cleanNum = parseFloat(str.replace(/[^0-9.-]+/g, ''));
    if (isNaN(cleanNum)) {
      return str;
    }
    return `S/. ${cleanNum.toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '1.5rem' }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '1rem' }}>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
            <h2 style={{ fontSize: '1.5rem', fontWeight: 800, color: 'var(--text-primary)' }}>
              Directorio de Clientes y Colaboradores
            </h2>
            <span className="security-pill">
              <ShieldCheck size={14} />
              <span>Campos Sensibles Cifrados en Tránsito</span>
            </span>
          </div>
          <p style={{ fontSize: '0.85rem', color: 'var(--text-secondary)', marginTop: '0.2rem' }}>
            Datos confidenciales (Email, Salario, DNI/SSN) viajan cifrados con AES-256-GCM y se descifran en la memoria del navegador.
          </p>
        </div>

        <button
          onClick={fetchUsers}
          disabled={isLoading}
          className="btn-demo-primary"
          style={{ padding: '0.65rem 1.2rem', fontSize: '0.85rem' }}
        >
          <RefreshCw size={16} className={isLoading ? 'animate-spin' : ''} />
          <span>{isLoading ? 'Consultando Router...' : 'Refrescar Datos'}</span>
        </button>
      </div>

      {/* Filter and Latency Bar */}
      <div className="demo-card" style={{ padding: '1rem 1.25rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '1rem' }}>
        <div style={{ display: 'flex', alignItems: 'center', background: 'var(--bg-main)', border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-sm)', padding: '0.5rem 0.8rem', width: 320 }}>
          <Search size={16} color="var(--text-muted)" style={{ marginRight: '0.5rem' }} />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Buscar por nombre, email o área..."
            style={{ background: 'transparent', border: 'none', color: 'var(--text-primary)', width: '100%', fontSize: '0.85rem' }}
          />
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
          <span>🔒 Canal: <strong style={{ color: 'var(--teal)' }}>Apollo Federation + FLE Go</strong></span>
        </div>
      </div>

      {error && (
        <div style={{ background: 'rgba(255, 82, 82, 0.15)', border: '1px solid var(--red)', color: '#ff8a80', padding: '1rem', borderRadius: 'var(--radius-md)' }}>
          ⚠️ {error}
        </div>
      )}

      {/* Directory Table */}
      <div className="demo-card" style={{ padding: 0, overflow: 'hidden' }}>
        <div style={{ overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: '0.88rem' }}>
            <thead>
              <tr style={{ background: 'rgba(0, 0, 0, 0.25)', borderBottom: '1px solid var(--border-subtle)', color: 'var(--text-muted)', fontSize: '0.75rem', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
                <th style={{ padding: '1rem' }}>ID</th>
                <th style={{ padding: '1rem' }}>Colaborador / Cliente</th>
                <th style={{ padding: '1rem' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                    <Lock size={12} color="var(--teal)" />
                    <span>Email (Cifrado FLE)</span>
                  </div>
                </th>
                <th style={{ padding: '1rem' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                    <Lock size={12} color="var(--teal)" />
                    <span>Salario Mensual (Cifrado FLE)</span>
                  </div>
                </th>
                <th style={{ padding: '1rem' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                    <Lock size={12} color="var(--teal)" />
                    <span>DNI / SSN (Cifrado FLE)</span>
                  </div>
                </th>
                <th style={{ padding: '1rem' }}>Área Corporativa</th>
              </tr>
            </thead>
            <tbody>
              {filteredUsers.length > 0 ? (
                filteredUsers.map((u) => (
                  <tr
                    key={u.id}
                    style={{
                      borderBottom: '1px solid var(--border-subtle)',
                      transition: 'background 0.15s ease',
                    }}
                    onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--surface-hover)')}
                    onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
                  >
                    <td style={{ padding: '1rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)' }}>#{u.id}</td>
                    <td style={{ padding: '1rem', fontWeight: 600, color: 'var(--text-primary)' }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                        <div style={{ width: 28, height: 28, borderRadius: '50%', background: 'var(--demo-blue)', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: '0.75rem', fontWeight: 700 }}>
                          {u.name.charAt(0)}
                        </div>
                        <span>{u.name}</span>
                      </div>
                    </td>
                    <td style={{ padding: '1rem', color: 'var(--text-secondary)' }}>
                      <span style={{
                        background: 'rgba(0, 212, 178, 0.08)',
                        border: '1px solid rgba(0, 212, 178, 0.2)',
                        padding: '2px 8px',
                        borderRadius: 4,
                        fontFamily: 'var(--font-mono)',
                        fontSize: '0.8rem',
                      }}>
                        {u.email}
                      </span>
                    </td>
                    <td style={{ padding: '1rem', fontWeight: 700, color: 'var(--teal)' }}>
                      <span style={{
                        background: 'rgba(0, 212, 178, 0.08)',
                        border: '1px solid rgba(0, 212, 178, 0.2)',
                        padding: '2px 8px',
                        borderRadius: 4,
                        fontFamily: 'var(--font-mono)',
                      }}>
                        {formatSalary(u.salary)}
                      </span>
                    </td>
                    <td style={{ padding: '1rem', fontFamily: 'var(--font-mono)', color: 'var(--text-primary)' }}>
                      <span style={{
                        background: 'rgba(0, 212, 178, 0.08)',
                        border: '1px solid rgba(0, 212, 178, 0.2)',
                        padding: '2px 8px',
                        borderRadius: 4,
                      }}>
                        {u.ssn}
                      </span>
                    </td>
                    <td style={{ padding: '1rem' }}>
                      <span style={{
                        background: 'var(--surface-hover)',
                        padding: '3px 10px',
                        borderRadius: 'var(--radius-sm)',
                        fontSize: '0.78rem',
                        color: 'var(--text-secondary)',
                      }}>
                        {u.department}
                      </span>
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={6} style={{ padding: '3rem', textAlign: 'center', color: 'var(--text-muted)' }}>
                    {isLoading ? 'Descifrando datos desde Apollo Router...' : 'No se encontraron registros'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
