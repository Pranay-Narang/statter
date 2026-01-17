export interface DatabaseInfo {
  name: string;
  size: string;
  size_bytes: number;
  owner: string;
  is_current: boolean;
}

export interface DatabasesResponse {
  databases: DatabaseInfo[];
  total: number;
  limited: boolean;
}
