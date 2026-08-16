import { create } from 'zustand';
import type { Table } from '../types/table';

interface TableState {
  tables: Table[];
  selectedTable: { schema: string; name: string } | null;
  searchQuery: string;
  sortBy: 'name' | 'size' | 'rows';
  sortOrder: 'asc' | 'desc';
  viewMode: 'list' | 'er-diagram' | 'monitoring';
  loading: boolean;
  error: string | null;

  setTables: (tables: Table[]) => void;
  setSelectedTable: (table: { schema: string; name: string } | null) => void;
  setSearchQuery: (query: string) => void;
  setSortBy: (sortBy: 'name' | 'size' | 'rows') => void;
  setSortOrder: (order: 'asc' | 'desc') => void;
  setViewMode: (mode: 'list' | 'er-diagram' | 'monitoring') => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

export const useTableStore = create<TableState>((set) => ({
  tables: [],
  selectedTable: null,
  searchQuery: '',
  sortBy: 'size',
  sortOrder: 'desc',
  viewMode: 'list',
  loading: false,
  error: null,

  setTables: (tables) => set({ tables }),
  setSelectedTable: (table) => set({ selectedTable: table }),
  setSearchQuery: (query) => set({ searchQuery: query }),
  setSortBy: (sortBy) => set({ sortBy }),
  setSortOrder: (order) => set({ sortOrder: order }),
  setViewMode: (mode) => set({ viewMode: mode }),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
}));
