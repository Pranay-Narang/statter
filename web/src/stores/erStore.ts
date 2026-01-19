import { create } from 'zustand';
import type { ERDiagram } from '../types/er-diagram';

interface ERState {
  diagram: ERDiagram | null;
  loading: boolean;
  error: string | null;
  setDiagram: (diagram: ERDiagram | null | ((prev: ERDiagram | null) => ERDiagram | null)) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

export const useERStore = create<ERState>((set) => ({
  diagram: null,
  loading: false,
  error: null,
  setDiagram: (diagram) => set((state) => ({
    diagram: typeof diagram === 'function' ? diagram(state.diagram) : diagram
  })),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
}));
