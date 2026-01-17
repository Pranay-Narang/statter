import { create } from 'zustand';
import type { DatabaseInfo } from '../types/database';

interface DatabaseState {
  databases: DatabaseInfo[];
  currentDatabase: string | null;
  loading: boolean;
  error: string | null;
  setDatabases: (databases: DatabaseInfo[]) => void;
  setCurrentDatabase: (database: string) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

export const useDatabaseStore = create<DatabaseState>((set) => ({
  databases: [],
  currentDatabase: null,
  loading: false,
  error: null,
  setDatabases: (databases) => set({ databases }),
  setCurrentDatabase: (database) => set({ currentDatabase: database }),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
}));
