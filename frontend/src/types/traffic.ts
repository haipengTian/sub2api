export type TrafficMetricKey = 'actual_cost' | 'account_cost' | 'requests' | 'tokens'

export type AccountHealthStatus =
  | 'healthy'
  | 'rate_limited'
  | 'overloaded'
  | 'temp_unschedulable'
  | 'error'
  | 'disabled'
  | 'idle'

export type BalanceAlertLevel = 'critical' | 'warning' | 'ok'

export type StabilityStatus = 'stable' | 'drifting' | 'scattered'

export type ConcentrationAlertLevel = 'high' | 'ok'

export interface TrafficGroupOption {
  id: number
  name: string
  platform: string
  rate_multiplier: number
  status: string
  affinity_enabled?: boolean
  max_users_per_account?: number
  bound_users_count?: number
}

export interface GroupAffinityPolicy {
  group_id: number
  enabled: boolean
  max_users_per_account: number
}

export interface UserGroupAffinityBinding {
  user_id: number
  group_id: number
  account_id: number
  assigned_by: string
}

export interface GroupAffinityRebalanceResult {
  group_id: number
  healthy_accounts: number
  total_users_balanced: number
  reassigned_count: number
  preserved_manual: number
}

export interface TrafficAccountBoundUser {
  user_id: number
  group_id: number
  group_name: string
  username: string
  email: string
  assigned_by: string
}

export interface TrafficUserPinnedAccount {
  group_id: number
  group_name: string
  account_id: number
  account_name: string
  assigned_by: string
}

export interface TrafficOverviewSummary {
  total_requests: number
  success_requests: number
  failed_requests: number
  success_rate: number
  total_tokens: number
  total_images: number
  total_actual_cost: number
  total_account_cost: number
  gross_profit: number
  gross_margin_pct: number
  active_users: number
  total_users: number
  active_accounts: number
  total_accounts: number
  healthy_accounts: number
  warning_accounts: number
  idle_accounts: number
  low_balance_users: number
  drifting_users?: number
  concentrated_accounts?: number
}

export interface TrafficFlowUserNode {
  id: number
  username: string
  email: string
  is_other?: boolean
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficFlowGroupNode {
  id: number
  name: string
  platform: string
  rate_multiplier: number
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficFlowAccountNode {
  id: number
  name: string
  platform: string
  type: string
  status: string
  health_status: AccountHealthStatus
  is_other?: boolean
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficUserGroupLink {
  user_id: number
  group_id: number
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficGroupAccountLink {
  group_id: number
  account_id: number
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficThreeHopPath {
  user_id: number
  group_id: number
  account_id: number
  requests: number
  tokens: number
  actual_cost: number
  account_cost: number
}

export interface TrafficFlowGraph {
  users: TrafficFlowUserNode[]
  groups: TrafficFlowGroupNode[]
  accounts: TrafficFlowAccountNode[]
  user_group_links: TrafficUserGroupLink[]
  group_account_links: TrafficGroupAccountLink[]
  paths: TrafficThreeHopPath[]
  all_paths?: TrafficThreeHopPath[]
  other_users_count?: number
  other_accounts_count?: number
}

export interface TrafficAccountTopUser {
  user_id: number
  username: string
  email: string
  requests: number
  actual_cost: number
  share_pct: number
}

export interface TrafficTopModel {
  model: string
  requests: number
  tokens: number
  actual_cost: number
}

export interface TrafficAccountLedger {
  id: number
  name: string
  platform: string
  type: string
  status: string
  schedulable: boolean
  priority: number
  concurrency: number
  rate_multiplier: number
  health_status: AccountHealthStatus
  health_reason?: string
  rate_limit_reset_at?: string
  overload_until?: string
  temp_unschedulable_until?: string
  last_used_at?: string
  group_names: string[]
  requests: number
  failed_requests: number
  success_rate: number
  tokens: number
  images: number
  avg_duration_ms: number
  avg_first_token_ms: number
  p95_first_token_ms: number
  actual_cost: number
  account_cost: number
  gross_profit: number
  gross_margin_pct: number
  unique_users?: number
  group_share_pct?: number
  concentration_alert?: ConcentrationAlertLevel
  bound_user_count?: number
  bound_users?: TrafficAccountBoundUser[]
  top_users: TrafficAccountTopUser[]
  top_models: TrafficTopModel[]
}

export interface TrafficUserAPIKeyBrief {
  id: number
  name: string
  group_id?: number
  group_name: string
  status: string
}

export interface TrafficUserTopAccount {
  account_id: number
  account_name: string
  platform: string
  requests: number
  actual_cost: number
  share_pct: number
}

export interface TrafficUserLedger {
  id: number
  username: string
  email: string
  status: string
  balance: number
  frozen_balance: number
  total_recharged: number
  concurrency: number
  last_active_at?: string
  requests: number
  failed_requests: number
  tokens: number
  images: number
  actual_cost: number
  account_cost: number
  gross_profit: number
  gross_margin_pct: number
  daily_avg_cost_7d: number
  estimated_days_left?: number | null
  balance_alert: BalanceAlertLevel
  distinct_accounts?: number
  primary_account_share_pct?: number
  stability_status?: StabilityStatus
  pinned_accounts?: TrafficUserPinnedAccount[]
  api_keys: TrafficUserAPIKeyBrief[]
  top_models: TrafficTopModel[]
  top_accounts: TrafficUserTopAccount[]
}

export interface TrafficOverviewAlert {
  severity: 'critical' | 'warning' | 'info'
  kind: string
  entity_type: 'account' | 'user' | 'group'
  entity_id: number
  entity_name: string
  message: string
}

export interface TrafficOverviewResponse {
  summary: TrafficOverviewSummary
  flow: TrafficFlowGraph
  accounts: TrafficAccountLedger[]
  users: TrafficUserLedger[]
  alerts: TrafficOverviewAlert[]
  models: string[]
  groups: TrafficGroupOption[]
}

export interface TrafficOverviewParams {
  start_date?: string
  end_date?: string
  timezone?: string
  platform?: string
  model?: string
  group_id?: number
  user_id?: number
  account_id?: number
  top_users?: number
  top_accounts?: number
}

export interface RouteDiagnoseParams {
  user_id?: number
  api_key_id?: number
  group_id?: number
  model?: string
}

export interface RouteDiagnoseCandidate {
  account_id: number
  name: string
  platform: string
  type: string
  effective_priority: number
  account_priority: number
  group_priority: number
  concurrency: number
  rate_multiplier: number
  status: string
  schedulable: boolean
  health_status: AccountHealthStatus
  eligible: boolean
  skip_reasons: string[]
  rate_limit_reset_at?: string
  overload_until?: string
  recent_24h_requests: number
  recent_24h_errors: number
  recent_24h_avg_ttft_ms: number
}

export interface RouteDiagnoseActualHit {
  account_id: number
  account_name: string
  requests: number
  share_pct: number
  actual_cost: number
  avg_ttft_ms: number
}

export interface RouteDiagnoseResponse {
  model: string
  user?: {
    id: number
    username: string
    email: string
    balance: number
    status: string
  }
  api_key?: {
    id: number
    name: string
    group_id?: number
    group_name: string
    status: string
  }
  group?: {
    id: number
    name: string
    platform: string
    rate_multiplier: number
    is_exclusive: boolean
    status: string
  }
  available_keys: TrafficUserAPIKeyBrief[]
  candidates: RouteDiagnoseCandidate[]
  recent_hits: RouteDiagnoseActualHit[]
  eligible_count: number
  skipped_count: number
  summary_message: string
}
