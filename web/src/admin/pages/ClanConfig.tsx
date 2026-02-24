import { useEffect, useState } from 'react';
import { toast } from 'sonner';
import { AlertCircle, Info, Save, Shield } from 'lucide-react';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { useClanConfig, useUpdateClanConfig } from '../hooks/useClanConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

const DISCORD_ROLE_HARD_LIMIT = 250;

export default function ClanConfig() {
  const { data: clanConfig, isLoading, error } = useClanConfig();
  const updateClanConfig = useUpdateClanConfig();

  const [maxDiscordSyncedClans, setMaxDiscordSyncedClans] = useState('50');
  const [adminNotificationChannelId, setAdminNotificationChannelId] = useState('');

  useEffect(() => {
    if (clanConfig) {
      setMaxDiscordSyncedClans(String(clanConfig.maxDiscordSyncedClans ?? 50));
      setAdminNotificationChannelId(clanConfig.adminNotificationChannelId || '');
    }
  }, [clanConfig]);

  const parsedMaxSynced = Number.parseInt(maxDiscordSyncedClans, 10);

  const handleSave = async () => {
    if (Number.isNaN(parsedMaxSynced) || parsedMaxSynced <= 0) {
      toast.error('Max synced clans must be greater than 0');
      return;
    }
    if (parsedMaxSynced > DISCORD_ROLE_HARD_LIMIT) {
      toast.error(`Max synced clans must be less than or equal to ${DISCORD_ROLE_HARD_LIMIT}`);
      return;
    }

    try {
      await updateClanConfig.mutateAsync({
        maxDiscordSyncedClans: parsedMaxSynced,
        adminNotificationChannelId: adminNotificationChannelId.trim(),
      });
      toast.success('Clan configuration saved');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to save configuration';
      toast.error(message);
    }
  };

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="Clan Config"
          description="Configure clan Discord sync limits and notifications"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="Clan Config"
          description="Configure clan Discord sync limits and notifications"
        />
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>
            Failed to load configuration. Please try refreshing the page.
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title="Clan Config"
        description="Configure clan Discord sync limits and notifications"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          Discord supports up to 250 roles per server. Max synced clans cannot exceed this limit.
        </AlertDescription>
      </Alert>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Shield className="h-5 w-5" />
            Clan Discord Sync Budget
          </CardTitle>
          <CardDescription>
            Control how many clans can receive Discord role sync and where requests are notified.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <div className="space-y-2">
            <Label htmlFor="maxDiscordSyncedClans">Max Discord Synced Clans</Label>
            <Input
              id="maxDiscordSyncedClans"
              type="number"
              min={1}
              value={maxDiscordSyncedClans}
              onChange={(e) => setMaxDiscordSyncedClans(e.target.value)}
            />
            <p className="text-xs text-muted-foreground">
              Maximum number of clans with active Discord role sync.
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="adminNotificationChannelId">Admin Notification Channel ID</Label>
            <Input
              id="adminNotificationChannelId"
              value={adminNotificationChannelId}
              onChange={(e) => setAdminNotificationChannelId(e.target.value)}
              placeholder="e.g., 123456789012345678"
            />
            <p className="text-xs text-muted-foreground">
              Channel where pending clan sync requests are posted.
            </p>
          </div>

          <div className="rounded-md border bg-muted/30 p-3 text-sm">
            <div className="font-medium">Discord Role Hard Limit</div>
            <div className="text-muted-foreground">{DISCORD_ROLE_HARD_LIMIT}</div>
          </div>

          <div className="flex justify-end">
            <Button onClick={handleSave} disabled={updateClanConfig.isPending}>
              <Save className="h-4 w-4 mr-2" />
              {updateClanConfig.isPending ? 'Saving...' : 'Save Clan Config'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
