export type Severity = 'critical' | 'high' | 'medium' | 'low' | 'info';
export type VulnStatus = 'open' | 'fixing' | 'fixed' | 'verified' | 'ignored';

export interface User {
  id: number;
  username: string;
  email: string;
  display_name: string;
  roles: string[];
}

export interface Asset {
  id: number;
  name: string;
  type: string;
  ip: string;
  url: string;
  owner: string;
  department: string;
  environment: string;
  tags: string;
  description: string;
  components?: Component[];
  created_at: string;
  updated_at: string;
}

export interface Component {
  id: number;
  asset_id: number;
  name: string;
  version: string;
  vendor: string;
  cpe: string;
  source: string;
  created_at: string;
  updated_at: string;
}

export interface Attachment {
  id: number;
  target_type: string;
  target_id: number;
  name: string;
  url: string;
  mime: string;
  size: number;
  kind: string;
}

export interface Vulnerability {
  id: number;
  asset_id: number;
  title: string;
  severity: Severity;
  cvss: number;
  cve: string;
  cwe: string;
  status: VulnStatus;
  description: string;
  poc: string;
  solution: string;
  reporter_id: number;
  reporter_name: string;
  assignee_id: number;
  assignee_name: string;
  due_date?: string;
  tags: string;
  attachments?: Attachment[];
  created_at: string;
  updated_at: string;
}

export interface Role {
  id: number;
  name: string;
  display_name: string;
  description: string;
  permissions?: { id: number; code: string }[];
}
