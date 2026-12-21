import React, { useState, useEffect } from 'react';
import { fleClient, NetworkLogEntry } from '../crypto/fleClient';
import { X, Radio } from 'lucide-react';

interface NetworkInspectorDrawerProps {
  isOpen: boolean;
  onClose: () => void;
}

export const NetworkInspectorDrawer: React.FC<NetworkInspectorDrawerProps> = ({ isOpen, onClose }) => {
  const [logs, setLogs] = useState<NetworkLogEntry[]>([]);
  const [selectedLog, setSelectedLog] = useState<NetworkLogEntry | null>(null);
  const [activeTab, setActiveTab] = useState<'raw' | 'decrypted' | 'headers'>('raw');
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setLogs(fleClient.getNetworkLogs());
    const unsubscribe = fleClient.onNetworkLogsChange((updatedLogs) => {
      setLogs([...updatedLogs]);
      if (!selectedLog && updatedLogs.length > 0) {
        setSelectedLog(updatedLogs[0]);
      }
    });
    return unsubscribe;
  }, [selectedLog]);

  if (!isOpen) return null;

  const currentEntry = selectedLog || (logs.length > 0 ? logs[0] : null);

  const handleCopy = (text: string) => {
    navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div style={{
      position: 'fixed',
      inset: 0,
      zIndex: 100,
      display: 'flex',
      justifyContent: 'flex-end',
      background: 'rgba(0, 0, 0, 0.65)',
      backdropFilter: 'blur(6px)',
    }}>
      <div style={{
        width: '100%',
        maxWidth: 720,
        height: '100%',
        background: 'var(--bg-main)',
        borderLeft: '1px solid var(--border-subtle)',
        display: 'flex',
        flexDirection: 'column',
        boxShadow: '-10px 0 40px rgba(0, 0, 0, 0.8)',
      }}>
        {/* Header */}
        <div style={{
          padding: '1.25rem 1.5rem',
          borderBottom: '1px solid var(--border-subtle)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          background: 'var(--surface-card)',
        }}>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <Radio size={18} color="var(--teal)" className="animate-pulse" />
              <h3 style={{ fontSize: '1.15rem', fontWeight: 800, color: 'var(--text-primary)' }}>
                Auditor de Red FLE (DevTools Inspector)
              </h3>
            </div>
            <p style={{ fontSize: '0.78rem', color: 'var(--text-secondary)', marginTop: '0.2rem' }}>
              Inspección en tiempo real de los payloads HTTP que viajan entre el Navegador y Apollo Router
            </p>
          </div>
          <button
            onClick={onClose}
            style={{ background: 'transparent', color: 'var(--text-muted)', padding: '0.4rem', borderRadius: '50%' }}
          >
            <X size={20} />
          </button>
        </div>

        {/* Log Stream Selector */}
        <div style={{
          padding: '0.75rem 1.5rem',
          background: 'rgba(0, 0, 0, 0.25)',
          borderBottom: '1px solid var(--border-subtle)',
          display: 'flex',
          gap: '0.5rem',
          overflowX: 'auto',
        }}>
          {logs.map((log) => (
            <button
              key={log.id}
              onClick={() => setSelectedLog(log)}
              style={{
                padding: '0.4rem 0.8rem',
                borderRadius: 'var(--radius-sm)',
                fontSize: '0.75rem',
                fontWeight: 600,
                background: currentEntry?.id === log.id ? 'var(--demo-blue)' : 'var(--surface-hover)',
                color: currentEntry?.id === log.id ? '#fff' : 'var(--text-secondary)',
                border: '1px solid var(--border-subtle)',
                whiteSpace: 'nowrap',
                display: 'flex',
                alignItems: 'center',
                gap: '6px',
              }}
            >
              <span>{log.operationName}</span>
              <span style={{ color: 'var(--teal)', fontSize: '0.7rem' }}>HTTP 200</span>
            </button>
          ))}
        </div>

        {currentEntry ? (
          <div style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden', padding: '1.25rem 1.5rem' }}>
            {/* Meta Bar */}
            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              background: 'var(--surface-card)',
              padding: '0.75rem 1rem',
              borderRadius: 'var(--radius-sm)',
              border: '1px solid var(--border-subtle)',
              marginBottom: '1rem',
              fontSize: '0.8rem',
            }}>
              <div>
                <span style={{ color: 'var(--text-muted)' }}>Endpoint: </span>
                <code style={{ color: 'var(--teal)', fontFamily: 'var(--font-mono)' }}>POST /api/graphql</code>
              </div>
              <div>
                <span style={{ color: 'var(--text-muted)' }}>Estado: </span>
                <strong style={{ color: 'var(--teal)' }}>HTTP 200 OK (FLE Activo)</strong>
              </div>
            </div>

            {/* Tab Bar */}
            <div style={{ display: 'flex', gap: '4px', borderBottom: '1px solid var(--border-subtle)', paddingBottom: '0.5rem', marginBottom: '0.75rem' }}>
              <button
                onClick={() => setActiveTab('raw')}
                style={{
                  padding: '0.4rem 0.9rem',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  borderRadius: 'var(--radius-sm)',
                  background: activeTab === 'raw' ? 'rgba(255, 82, 82, 0.15)' : 'transparent',
                  color: activeTab === 'raw' ? 'var(--red)' : 'var(--text-muted)',
                  border: activeTab === 'raw' ? '1px solid rgba(255, 82, 82, 0.3)' : '1px solid transparent',
                }}
              >
                🔒 Lo que Viaja por Internet (Cifrado)
              </button>

              <button
                onClick={() => setActiveTab('decrypted')}
                style={{
                  padding: '0.4rem 0.9rem',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  borderRadius: 'var(--radius-sm)',
                  background: activeTab === 'decrypted' ? 'rgba(0, 212, 178, 0.15)' : 'transparent',
                  color: activeTab === 'decrypted' ? 'var(--teal)' : 'var(--text-muted)',
                  border: activeTab === 'decrypted' ? '1px solid rgba(0, 212, 178, 0.3)' : '1px solid transparent',
                }}
              >
                🔓 Lo que Ve la App (Descifrado en RAM)
              </button>

              <button
                onClick={() => setActiveTab('headers')}
                style={{
                  padding: '0.4rem 0.9rem',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  borderRadius: 'var(--radius-sm)',
                  background: activeTab === 'headers' ? 'rgba(27, 153, 139, 0.15)' : 'transparent',
                  color: activeTab === 'headers' ? '#58a6ff' : 'var(--text-muted)',
                  border: activeTab === 'headers' ? '1px solid rgba(27, 153, 139, 0.3)' : '1px solid transparent',
                }}
              >
                📋 Cabeceras de Seguridad
              </button>
            </div>

            {/* Code Block Container */}
            <div style={{
              flex: 1,
              background: '#040914',
              border: '1px solid var(--border-subtle)',
              borderRadius: 'var(--radius-md)',
              padding: '1rem',
              overflowY: 'auto',
              position: 'relative',
            }}>
              <button
                onClick={() => handleCopy(
                  JSON.stringify(
                    activeTab === 'raw'
                      ? currentEntry.rawEncryptedResponse
                      : activeTab === 'decrypted'
                      ? currentEntry.decryptedResponse
                      : currentEntry.requestHeaders,
                    null,
                    2
                  )
                )}
                style={{
                  position: 'absolute',
                  top: 10,
                  right: 10,
                  background: 'var(--surface-hover)',
                  border: '1px solid var(--border-subtle)',
                  color: 'var(--text-secondary)',
                  padding: '4px 8px',
                  borderRadius: 4,
                  fontSize: '0.72rem',
                }}
              >
                {copied ? '✅ Copiado' : '📋 Copiar'}
              </button>

              <pre style={{
                fontFamily: 'var(--font-mono)',
                fontSize: '0.82rem',
                lineHeight: 1.5,
                color: activeTab === 'raw' ? '#ffa657' : '#7ee787',
              }}>
                {JSON.stringify(
                  activeTab === 'raw'
                    ? currentEntry.rawEncryptedResponse
                    : activeTab === 'decrypted'
                    ? currentEntry.decryptedResponse
                    : currentEntry.requestHeaders,
                  null,
                  2
                )}
              </pre>
            </div>
          </div>
        ) : (
          <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)' }}>
            Realiza una consulta en la aplicación para ver el tráfico cifrado.
          </div>
        )}
      </div>
    </div>
  );
};
