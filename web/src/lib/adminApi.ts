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

// Clan config types
export interface ClanConfig {
  maxDiscordSyncedClans: number;
  adminNotificationChannelId: string;
}

export async function getClanConfig(): Promise<ClanConfig> {
  const response = await fetch(`${getApiBaseUrl()}/clan`, {
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Failed to fetch clan config');
  }
  return response.json();
}

export async function updateClanConfig(config: ClanConfig): Promise<ClanConfig> {
  const response = await fetch(`${getApiBaseUrl()}/clan`, {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(config),
  });
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'Failed to update clan config');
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
