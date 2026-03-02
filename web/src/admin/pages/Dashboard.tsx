import { Link } from 'react-router-dom';
import {
  Settings,
  CheckCircle2,
  XCircle,
  Trophy,
  Medal,
  Swords,
  Gamepad2,
  Users,
  UserPlus,
  Shield,
} from 'lucide-react';
import PageHeader from '../components/shared/PageHeader';
import { useConfig } from '../hooks/useConfig';
import { useRoleMappings } from '../hooks/useRoleMappings';
import { useLeaderboardPostConfig } from '../hooks/useLeaderboardPostConfig';
import { useRankConfig } from '../hooks/useRankConfig';
import { useMatchConfig } from '../hooks/useMatchConfig';
import { useGameLaunchConfig } from '../hooks/useGameLaunchConfig';
import { useDiscordRoleAliases } from '../hooks/useDiscordRoles';
import { usePartyConfig } from '../hooks/usePartyConfig';
import { useClanSync } from '../hooks/useClanSync';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';

interface FeatureStatusCardProps {
  title: string;
  icon: React.ReactNode;
  isConfigured: boolean;
  summary?: string;
  linkTo: string;
  isLoading?: boolean;
}

function FeatureStatusCard({
  title,
  icon,
  isConfigured,
  summary,
  linkTo,
  isLoading,
}: FeatureStatusCardProps) {
  return (
    <Card className="hover:bg-accent/50 transition-colors">
      <Link to={linkTo} className="block">
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="text-sm font-medium flex items-center gap-2">
            {icon}
            {title}
          </CardTitle>
          {isLoading ? (
            <Skeleton className="h-5 w-20" />
          ) : (
            <Badge variant={isConfigured ? 'default' : 'secondary'}>
              {isConfigured ? 'Configured' : 'Not Configured'}
            </Badge>
          )}
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <Skeleton className="h-4 w-32" />
          ) : (
            <p className="text-xs text-muted-foreground truncate">
              {isConfigured && summary ? summary : 'Click to configure'}
            </p>
          )}
        </CardContent>
      </Link>
    </Card>
  );
}

export default function Dashboard() {
  const { data: config, isLoading: configLoading, isError: configError } = useConfig();
  const { data: mappingsData, isLoading: mappingsLoading } = useRoleMappings();
  const { data: leaderboardPostConfig, isLoading: leaderboardPostLoading } =
    useLeaderboardPostConfig();
  const { data: rankConfig, isLoading: rankLoading } = useRankConfig();
  const { data: matchConfig, isLoading: matchLoading } = useMatchConfig();
  const { data: gameLaunchConfig, isLoading: gameLaunchLoading } = useGameLaunchConfig();
  const { data: roleAliasesData, isLoading: roleAliasesLoading } = useDiscordRoleAliases();
  const { data: partyConfig, isLoading: partyLoading } = usePartyConfig();
  const { data: clanSyncData, isLoading: clanSyncLoading } = useClanSync();

  const mappingsCount = mappingsData?.mappings?.length ?? 0;
  const enabledMappingsCount = mappingsData?.mappings?.filter((m) => m.enabled).length ?? 0;

  // Feature configuration status checks
  const isLeaderboardPostConfigured = Boolean(leaderboardPostConfig?.leaderboardId);
  const isRankConfigured = Boolean(rankConfig?.leaderboardId);
  const isSessionConfigured = Boolean(
    matchConfig?.partyConfigurationName || matchConfig?.versusConfigurationName
  );
  const launchKeys = Object.keys(gameLaunchConfig?.launchCommands ?? {});
  const isGameLaunchConfigured = Boolean(gameLaunchConfig?.enabled && launchKeys.length > 0);
  const hasPartyRequiredFields = Boolean(
    partyConfig?.sessionTemplateName?.trim() && partyConfig?.voiceChannelCategory?.trim()
  );
  const isPartyConfigured = Boolean(partyConfig?.enabled && hasPartyRequiredFields);
  const roleAliasesCount = roleAliasesData?.roles
    ? Object.keys(roleAliasesData.roles).length
    : 0;
  const clanSyncPending = clanSyncData?.summary?.pending ?? 0;
  const clanSyncApproved = clanSyncData?.summary?.approved ?? 0;
  const hasClanSyncRequests = (clanSyncData?.summary?.total ?? 0) > 0;

  return (
    <div>
      <PageHeader title="Dashboard" description="Overview of your Discord integration" />

      {/* Row 1: Core Integration Stats */}
      <div className="grid gap-4 md:grid-cols-2 mb-6">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">Discord Guild</CardTitle>
            {configLoading ? (
              <Skeleton className="h-4 w-4" />
            ) : configError ? (
              <XCircle className="h-4 w-4 text-destructive" />
            ) : (
              <CheckCircle2 className="h-4 w-4 text-green-500" />
            )}
          </CardHeader>
          <CardContent>
            {configLoading ? (
              <Skeleton className="h-8 w-32" />
            ) : configError ? (
              <>
                <Badge variant="destructive">Not Connected</Badge>
                <p className="text-xs text-muted-foreground mt-1">Failed to load configuration</p>
              </>
            ) : (
              <>
                <div className="text-lg font-mono truncate">{config?.guildId || '-'}</div>
                <p className="text-xs text-muted-foreground">Connected Discord server</p>
              </>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">Namespace</CardTitle>
            <Settings className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            {configLoading ? (
              <Skeleton className="h-8 w-24" />
            ) : (
              <>
                <div className="text-lg font-mono truncate">{config?.namespace || '-'}</div>
                <p className="text-xs text-muted-foreground">AccelByte namespace</p>
              </>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Row 2: Feature Status Grid */}
      <h3 className="text-lg font-semibold mb-4">Feature Status</h3>
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3 mb-6">
        <FeatureStatusCard
          title="Role Mappings"
          icon={<Users className="h-4 w-4" />}
          isConfigured={mappingsCount > 0}
          summary={
            mappingsCount > 0
              ? `${mappingsCount} mappings (${enabledMappingsCount} enabled)`
              : undefined
          }
          linkTo="/config/role-mappings"
          isLoading={mappingsLoading}
        />

        <FeatureStatusCard
          title="Leaderboard Post"
          icon={<Trophy className="h-4 w-4" />}
          isConfigured={isLeaderboardPostConfigured}
          summary={
            isLeaderboardPostConfigured
              ? `${leaderboardPostConfig?.leaderboardId} • Top ${leaderboardPostConfig?.topN}`
              : undefined
          }
          linkTo="/config/leaderboard-post"
          isLoading={leaderboardPostLoading}
        />

        <FeatureStatusCard
          title="Rank Command"
          icon={<Medal className="h-4 w-4" />}
          isConfigured={isRankConfigured}
          summary={
            isRankConfigured
              ? `${rankConfig?.leaderboardId} • ${rankConfig?.statisticKeys?.length ?? 0} stat keys`
              : undefined
          }
          linkTo="/config/rank"
          isLoading={rankLoading}
        />

        <FeatureStatusCard
          title="Session Config"
          icon={<Swords className="h-4 w-4" />}
          isConfigured={isSessionConfigured}
          summary={
            isSessionConfigured
              ? [matchConfig?.partyConfigurationName, matchConfig?.versusConfigurationName]
                  .filter(Boolean)
                  .join(' + ')
              : undefined
          }
          linkTo="/config/match"
          isLoading={matchLoading}
        />

        <FeatureStatusCard
          title="Game Launch"
          icon={<Gamepad2 className="h-4 w-4" />}
          isConfigured={isGameLaunchConfigured}
          summary={
            isGameLaunchConfigured
              ? `Enabled • ${launchKeys.join(', ')}`
              : launchKeys.length > 0 && !gameLaunchConfig?.enabled
                ? 'Disabled'
                : 'Session Config → Game Launch tab'
          }
          linkTo="/config/match"
          isLoading={gameLaunchLoading}
        />

        <FeatureStatusCard
          title="Party Config"
          icon={<UserPlus className="h-4 w-4" />}
          isConfigured={isPartyConfigured}
          summary={
            hasPartyRequiredFields
              ? `${partyConfig?.enabled ? 'Enabled' : 'Disabled'} • ${partyConfig?.sessionTemplateName}`
              : undefined
          }
          linkTo="/config/party"
          isLoading={partyLoading}
        />

        <FeatureStatusCard
          title="Role Aliases"
          icon={<Users className="h-4 w-4" />}
          isConfigured={roleAliasesCount > 0}
          summary={
            roleAliasesCount > 0
              ? `${roleAliasesCount} aliases configured`
              : 'Role Mappings → Discord Roles tab'
          }
          linkTo="/config/role-mappings"
          isLoading={roleAliasesLoading}
        />

        <FeatureStatusCard
          title="Clan Sync"
          icon={<Shield className="h-4 w-4" />}
          isConfigured={hasClanSyncRequests}
          summary={
            hasClanSyncRequests
              ? `${clanSyncApproved} approved • ${clanSyncPending} pending`
              : undefined
          }
          linkTo="/config/clan-sync"
          isLoading={clanSyncLoading}
        />
      </div>

      {/* Row 3: Quick Actions */}
      <h3 className="text-lg font-semibold mb-4">Quick Actions</h3>
      <Card className="mb-6">
        <CardContent className="flex flex-wrap gap-3 pt-6">
          <Button variant="outline" asChild>
            <Link to="/config/general">
              <Settings className="h-4 w-4 mr-2" />
              General Settings
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/role-mappings">
              <Users className="h-4 w-4 mr-2" />
              Role Mappings
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/leaderboard-post">
              <Trophy className="h-4 w-4 mr-2" />
              Leaderboard Post
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/rank">
              <Medal className="h-4 w-4 mr-2" />
              Rank Command
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/match">
              <Swords className="h-4 w-4 mr-2" />
              Session Config
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/party">
              <UserPlus className="h-4 w-4 mr-2" />
              Party Config
            </Link>
          </Button>
          <Button variant="outline" asChild>
            <Link to="/config/clan-sync">
              <Shield className="h-4 w-4 mr-2" />
              Clan Sync
            </Link>
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
