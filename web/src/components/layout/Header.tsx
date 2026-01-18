import { useEffect } from 'react';
import { useDatabaseStore } from '../../stores/databaseStore';
import { api } from '../../services/api';
import { CustomSelect } from '../common/CustomSelect';

export function Header() {
  const { databases, currentDatabase, setDatabases, setCurrentDatabase, setLoading, setError } = useDatabaseStore();

  useEffect(() => {
    loadDatabases();
  }, []);

  const loadDatabases = async () => {
    try {
      setLoading(true);
      const response = await api.getDatabases();
      setDatabases(response.databases);
      const current = response.databases.find(db => db.is_current);
      if (current) {
        setCurrentDatabase(current.name);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load databases');
    } finally {
      setLoading(false);
    }
  };

  const handleDatabaseSwitch = async (dbName: string) => {
    if (dbName === currentDatabase) return; // Don't switch if same database

    try {
      setLoading(true);
      setError(null);
      await api.switchDatabase(dbName);
      setCurrentDatabase(dbName);
      // Small delay before reload to ensure backend switch completes
      setTimeout(() => {
        window.location.reload();
      }, 100);
    } catch (err) {
      console.error('Database switch error:', err);
      setError(err instanceof Error ? err.message : 'Failed to switch database');
      setLoading(false);
    }
  };

  const databaseOptions = databases.map((db: any) => ({
    value: db.name,
    label: `${db.name} (${db.size})`,
  }));

  return (
    <header className="bg-gradient-to-r from-blue-600 to-blue-700 border-b border-blue-800 px-6 py-4 shadow-md">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-3">
          <div className="flex items-center space-x-2">
            <svg className="w-8 h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4m0 5c0 2.21-3.582 4-8 4s-8-1.79-8-4" />
            </svg>
            <h1 className="text-2xl font-bold text-white">Statter</h1>
          </div>
          <div className="h-6 w-px bg-blue-400"></div>
          <span className="text-sm text-blue-100">PostgreSQL Schema Explorer</span>
        </div>

        <div style={{ minWidth: '250px' }}>
          <CustomSelect
            value={currentDatabase || ''}
            options={databaseOptions}
            onChange={handleDatabaseSwitch}
          />
        </div>
      </div>
    </header>
  );
}
