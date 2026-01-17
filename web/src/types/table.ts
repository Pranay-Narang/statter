export interface Table {
  schema: string;
  name: string;
  total_size: string;
  total_size_bytes: number;
  table_size: string;
  table_size_bytes: number;
  indexes_size: string;
  indexes_size_bytes: number;
  toast_size: string;
  toast_size_bytes: number;
  estimated_rows: number;
  type: 'table' | 'view' | 'materialized_view' | 'partitioned_table';
  parent_table?: string;
}

export interface Column {
  name: string;
  position: number;
  data_type: string;
  char_max_length?: number;
  numeric_precision?: number;
  numeric_scale?: number;
  is_nullable: boolean;
  default?: string;
  description?: string;
  is_primary_key: boolean;
  is_foreign_key: boolean;
  foreign_key_ref?: ForeignKeyReference;
  is_indexed: boolean;
  is_unique: boolean;
}

export interface ForeignKeyReference {
  schema: string;
  table: string;
  column: string;
  constraint_name: string;
  on_delete: string;
  on_update: string;
}

export interface Index {
  name: string;
  definition: string;
  size: string;
  size_bytes: number;
  type: string;
  columns: string[];
  is_unique: boolean;
  is_primary: boolean;
  scans: number;
  tuples_read: number;
  tuples_fetched: number;
  is_unused: boolean;
}

export interface Constraint {
  name: string;
  type: string;
  definition: string;
  referenced_table?: string;
}

export interface TableStats {
  seq_scans: number;
  seq_tup_read: number;
  idx_scans: number;
  idx_tup_fetch: number;
  inserts: number;
  updates: number;
  deletes: number;
  live_tuples: number;
  dead_tuples: number;
  dead_tuple_percent: number;
  last_vacuum?: string;
  last_autovacuum?: string;
  last_analyze?: string;
  last_autoanalyze?: string;
  vacuum_count: number;
  autovacuum_count: number;
  analyze_count: number;
  autoanalyze_count: number;
}

export interface Dependency {
  type: 'foreign_key_in' | 'foreign_key_out' | 'view';
  schema: string;
  name: string;
  details: string;
  constraint_name?: string;
}

export interface PartitionInfo {
  is_partitioned: boolean;
  partition_key?: string;
  partitions?: ChildPartition[];
}

export interface ChildPartition {
  name: string;
  bound: string;
  size: string;
  size_bytes: number;
  estimated_rows: number;
}
