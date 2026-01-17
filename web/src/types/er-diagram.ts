export interface ERDiagram {
  nodes: ERNode[];
  relationships: Relationship[];
  total_tables: number;
  limited: boolean;
}

export interface ERNode {
  schema: string;
  name: string;
  type: string;
  columns: ERColumn[];
  total_columns: number;
  row_count: number;
  size: string;
  size_bytes: number;
}

export interface ERColumn {
  name: string;
  data_type: string;
  is_primary_key: boolean;
  is_foreign_key: boolean;
  is_indexed: boolean;
  is_unique: boolean;
}

export interface Relationship {
  constraint_name: string;
  from_schema: string;
  from_table: string;
  from_column: string;
  to_schema: string;
  to_table: string;
  to_column: string;
  cardinality: '1:1' | 'N:1';
  on_delete: string;
  on_update: string;
}
