export interface AASDataPoint {
  timestamp: string;
  total_aas: number;
  by_wait_event: Record<string, number>;
  by_query: Record<string, number>;
  by_user: Record<string, number>;
  by_database: Record<string, number>;
}

export interface QueryAASData {
  query_hash: string;
  query_text: string;
  query_truncated: string;
  aas: number;
  calls: number;
  avg_time: number;
  total_time: number;
  wait_events: Record<string, number>;
}

export interface WaitEventData {
  event_type: string;
  event_name: string;
  aas: number;
  percentage: number;
}

export interface ActivitySnapshot {
  timestamp: string;
  active_sessions: ActiveSession[];
}

export interface ActiveSession {
  pid: number;
  user: string;
  database: string;
  application_name: string;
  state: string;
  wait_event_type?: string;
  wait_event?: string;
  query: string;
  query_hash: string;
  backend_start: string;
  state_change: string;
}

export interface MonitoringStatus {
  running: boolean;
  bufferSize: number;
  statsEnabled: boolean;
  maxAAS: number;
}
