import { getApiBase } from './basePath';

const getApiBaseUrl = () => getApiBase();

export interface User {
  userId: string;
  displayName: string;
  emailAddress: string;
}

export interface AuthCheckResponse {
  authenticated: boolean;
  reason?: 'not_logged_in' | 'no_permission';
  message?: string;
  loginUrl?: string;
  user?: User;
}

export async function checkAuth(): Promise<AuthCheckResponse> {
  const response = await fetch(`${getApiBaseUrl()}/auth/check`, {
    credentials: 'include',
  });
  return response.json();
}

// Config types
export interface ConfigResponse {
  namespace: string;
  guildId: string;
}

export async function getConfig(): Promise<ConfigResponse> {
  const response = await fetch(`${getApiBaseUrl()}/config`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch config');
  }
  return response.json();
}

// Role mappings types
export interface RoleMapping {
  entitlementSku: string;
  discordRoles: string[];
  enabled: boolean;
}

export interface RoleMappingsResponse {
  mappings: RoleMapping[];
  total: number;
}

export async function getRoleMappings(): Promise<RoleMappingsResponse> {
  const response = await fetch(`${getApiBaseUrl()}/role-mappings`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch role mappings');
  }
  return response.json();
}

export interface CreateRoleMappingRequest {
  entitlementSku: string;
  discordRoles: string[];
  enabled: boolean;
}

export async function createRoleMapping(data: CreateRoleMappingRequest): Promise<RoleMapping> {
  const response = await fetch(`${getApiBaseUrl()}/role-mappings`, {
    method: 'POST',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to create role mapping');
  }
  return response.json();
}

export interface UpdateRoleMappingRequest {
  discordRoles?: string[];
  enabled?: boolean;
}

export async function updateRoleMapping(
  sku: string,
  data: UpdateRoleMappingRequest
): Promise<RoleMapping> {
  const response = await fetch(`${getApiBaseUrl()}/role-mappings/${encodeURIComponent(sku)}`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update role mapping');
  }
  return response.json();
}

export async function deleteRoleMapping(sku: string): Promise<void> {
  const response = await fetch(`${getApiBaseUrl()}/role-mappings/${encodeURIComponent(sku)}`, {
    method: 'DELETE',
    credentials: 'include',
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to delete role mapping');
  }
}

// Discord roles types
export interface DiscordRole {
  id: string;
  name: string;
  color: number;
  position: number;
}

export interface DiscordRolesResponse {
  roles: DiscordRole[];
}

export async function getDiscordRoles(): Promise<DiscordRolesResponse> {
  const response = await fetch(`${getApiBaseUrl()}/discord/roles`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch Discord roles');
  }
  return response.json();
}

// Discord role aliases (stored config: name -> roleID)
export interface DiscordRoleAliasesResponse {
  roles: Record<string, string>; // name -> roleID
}

export async function getDiscordRoleAliases(): Promise<DiscordRoleAliasesResponse> {
  const response = await fetch(`${getApiBaseUrl()}/discord-role-aliases`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch Discord role aliases');
  }
  return response.json();
}

export async function updateDiscordRoleAliases(
  roles: Record<string, string>
): Promise<DiscordRoleAliasesResponse> {
  const response = await fetch(`${getApiBaseUrl()}/discord-role-aliases`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ roles }),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update Discord role aliases');
  }
  return response.json();
}

// Leaderboard post config types
export interface LeaderboardPostConfig {
  leaderboardId: string;
  cycleId?: string;
  channelId: string;
  topN: number;
  embedTitle?: string;
  embedColor?: number;
  entryFormat?: string;
  mentionLinked?: boolean;
  headerText?: string;
  footerText?: string;
  useCodeBlock?: boolean;
}

export async function getLeaderboardPostConfig(): Promise<LeaderboardPostConfig> {
  const response = await fetch(`${getApiBaseUrl()}/leaderboard-post`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch leaderboard post config');
  }
  return response.json();
}

export async function updateLeaderboardPostConfig(
  config: LeaderboardPostConfig
): Promise<LeaderboardPostConfig> {
  const response = await fetch(`${getApiBaseUrl()}/leaderboard-post`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update leaderboard post config');
  }
  return response.json();
}

// Rank config types
export interface RankConfig {
  onlyAllowMe: boolean;
  leaderboardId: string;
  statisticKeys: string[];
  botMessage: string;
}

export async function getRankConfig(): Promise<RankConfig> {
  const response = await fetch(`${getApiBaseUrl()}/rank`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch rank config');
  }
  return response.json();
}

export async function updateRankConfig(config: RankConfig): Promise<RankConfig> {
  const response = await fetch(`${getApiBaseUrl()}/rank`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update rank config');
  }
  return response.json();
}

// Match config types
export interface MatchConfig {
  partyConfigurationName: string;
  versusConfigurationName: string;
}

export async function getMatchConfig(): Promise<MatchConfig> {
  const response = await fetch(`${getApiBaseUrl()}/match`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch match config');
  }
  return response.json();
}

export async function updateMatchConfig(config: MatchConfig): Promise<MatchConfig> {
  const response = await fetch(`${getApiBaseUrl()}/match`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update match config');
  }
  return response.json();
}

// Party config types
export interface PartyConfig {
  enabled: boolean;
  sessionTemplateName: string;
  voiceChannelCategory: string;
  cleanupIntervalSeconds: number;
}

export async function getPartyConfig(): Promise<PartyConfig> {
  const response = await fetch(`${getApiBaseUrl()}/party`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch party config');
  }
  return response.json();
}

export async function updatePartyConfig(config: PartyConfig): Promise<PartyConfig> {
  const response = await fetch(`${getApiBaseUrl()}/party`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update party config');
  }
  return response.json();
}

// Game Launch config types
export interface GameLaunchConfig {
  launchCommands: Record<string, string>;
  enabled: boolean;
}

export async function getGameLaunchConfig(): Promise<GameLaunchConfig> {
  const response = await fetch(`${getApiBaseUrl()}/game-launch`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch game launch config');
  }
  return response.json();
}

export async function updateGameLaunchConfig(config: GameLaunchConfig): Promise<GameLaunchConfig> {
  const response = await fetch(`${getApiBaseUrl()}/game-launch`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update game launch config');
  }
  return response.json();
}

// Statistics role mappings types
export type ComparisonOperator = 'gte' | 'gt' | 'lte' | 'lt' | 'eq';

export interface StatisticsRoleMapping {
  id: string;
  statCode: string;
  operator: ComparisonOperator;
  threshold: number;
  discordRoles: string[];
  enabled: boolean;
}

export interface StatisticsRoleMappingsResponse {
  mappings: StatisticsRoleMapping[];
  total: number;
}

export interface CreateStatisticsRoleMappingRequest {
  statCode: string;
  operator: ComparisonOperator;
  threshold: number;
  discordRoles: string[];
  enabled: boolean;
}

export interface UpdateStatisticsRoleMappingRequest {
  statCode?: string;
  operator?: ComparisonOperator;
  threshold?: number;
  discordRoles?: string[];
  enabled?: boolean;
}

export async function getStatisticsRoleMappings(): Promise<StatisticsRoleMappingsResponse> {
  const response = await fetch(`${getApiBaseUrl()}/statistics-role-mappings`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch statistics role mappings');
  }
  return response.json();
}

export async function createStatisticsRoleMapping(
  data: CreateStatisticsRoleMappingRequest
): Promise<StatisticsRoleMapping> {
  const response = await fetch(`${getApiBaseUrl()}/statistics-role-mappings`, {
    method: 'POST',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to create statistics role mapping');
  }
  return response.json();
}

export async function updateStatisticsRoleMapping(
  id: string,
  data: UpdateStatisticsRoleMappingRequest
): Promise<StatisticsRoleMapping> {
  const response = await fetch(
    `${getApiBaseUrl()}/statistics-role-mappings/${encodeURIComponent(id)}`,
    {
      method: 'PUT',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(data),
    }
  );
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update statistics role mapping');
  }
  return response.json();
}

export async function deleteStatisticsRoleMapping(id: string): Promise<void> {
  const response = await fetch(
    `${getApiBaseUrl()}/statistics-role-mappings/${encodeURIComponent(id)}`,
    {
      method: 'DELETE',
      credentials: 'include',
    }
  );
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to delete statistics role mapping');
  }
}

// Clan sync types
export interface ClanInfo {
  memberCount: number;
  maxMembers: number;
  joinType: string;
  leaderCount: number;
}

export interface ClanSyncRequestInfo {
  abGroupId: string;
  groupName: string;
  requesterAbUserId: string;
  requesterDiscordId: string;
  status: 'pending' | 'approved' | 'rejected' | 'revoked';
  discordRoleId?: string;
  rejectReason?: string;
  requestedAt: string;
  decidedAt?: string;
  decidedBy?: string;
  clanInfo?: ClanInfo | null;
}

export interface ClanSyncSummary {
  total: number;
  pending: number;
  approved: number;
  rejected: number;
  revoked: number;
}

export interface ClanSyncResponse {
  requests: ClanSyncRequestInfo[];
  summary: ClanSyncSummary;
  maxSyncedClans: number;
  budgetRemaining: number;
}

export async function getClanSync(): Promise<ClanSyncResponse> {
  const response = await fetch(`${getApiBaseUrl()}/clan-sync`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to fetch clan sync data');
  return response.json();
}

export async function approveClanSync(groupId: string): Promise<void> {
  const response = await fetch(`${getApiBaseUrl()}/clan-sync/${groupId}/approve`, {
    method: 'POST',
    credentials: 'include',
  });
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.message || 'Failed to approve sync request');
  }
}

export async function rejectClanSync(groupId: string, reason?: string): Promise<void> {
  const response = await fetch(`${getApiBaseUrl()}/clan-sync/${groupId}/reject`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ reason: reason || '' }),
  });
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.message || 'Failed to reject sync request');
  }
}

export async function revokeClanSync(groupId: string): Promise<void> {
  const response = await fetch(`${getApiBaseUrl()}/clan-sync/${groupId}/revoke`, {
    method: 'POST',
    credentials: 'include',
  });
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.message || 'Failed to revoke sync');
  }
}

export async function updateClanSyncMax(maxSyncedClans: number): Promise<void> {
  const response = await fetch(`${getApiBaseUrl()}/clan-sync/config`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ maxSyncedClans }),
  });
  if (!response.ok) throw new Error('Failed to update max synced clans');
}
