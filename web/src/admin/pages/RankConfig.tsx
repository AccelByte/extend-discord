import { useEffect, useMemo, useState } from 'react';
import { toast } from 'sonner';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { useRankConfig, useUpdateRankConfig } from '../hooks/useRankConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { AlertCircle, Info, Save } from 'lucide-react';

const defaultTemplate = '${user} is ranked #${rank}';

function renderPreview(template: string, mention: string, rank: string, stats: Record<string, string>) {
  const baseTemplate = template.trim() === '' ? defaultTemplate : template;
  let result = baseTemplate.replaceAll('${user}', mention).replaceAll('${rank}', rank);

  Object.entries(stats).forEach(([key, value]) => {
    const placeholder = '${' + key + '}';
    result = result.replaceAll(placeholder, value);
  });

  return result;
}

export default function RankConfig() {
  const { data: config, isLoading, error } = useRankConfig();
  const updateConfig = useUpdateRankConfig();

  const [onlyAllowMe, setOnlyAllowMe] = useState(false);
  const [leaderboardId, setLeaderboardId] = useState('');
  const [statisticKeysInput, setStatisticKeysInput] = useState('');
  const [botMessage, setBotMessage] = useState('');

  useEffect(() => {
    if (config) {
      setOnlyAllowMe(config.onlyAllowMe || false);
      setLeaderboardId(config.leaderboardId || '');
      setStatisticKeysInput((config.statisticKeys || []).join(', '));
      setBotMessage(config.botMessage || '');
    }
  }, [config]);

  const statisticKeys = useMemo(() => {
    return statisticKeysInput
      .split(',')
      .map((key) => key.trim())
      .filter((key) => key.length > 0);
  }, [statisticKeysInput]);

  const previewStats = useMemo(() => {
    const keys = statisticKeys.length > 0 ? statisticKeys : ['mmr', 'kda'];
    return keys.reduce<Record<string, string>>((acc, key, index) => {
      acc[key] = String(1200 + index * 50);
      return acc;
    }, {});
  }, [statisticKeys]);

  const previewMessage = useMemo(() => {
    return renderPreview(
      botMessage,
      '<@1234567890>',
      '5',
      previewStats
    );
  }, [botMessage, previewStats]);

  const handleSave = async () => {
    if (leaderboardId.trim() === '') {
      toast.error('Leaderboard ID is required');
      return;
    }
    if (statisticKeys.length === 0) {
      toast.error('Statistic keys must not be empty');
      return;
    }
    if (botMessage.trim() === '') {
      toast.error('Bot message is required');
      return;
    }

    try {
      await updateConfig.mutateAsync({
        onlyAllowMe,
        leaderboardId: leaderboardId.trim(),
        statisticKeys,
        botMessage,
      });
      toast.success('Rank configuration saved');
    } catch (err) {
      toast.error('Failed to save configuration');
    }
  };

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="Rank Command"
          description="Configure the /rank message and data source"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="Rank Command"
          description="Configure the /rank message and data source"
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
        title="Rank Command"
        description="Configure the /rank message and data source"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          Configure which leaderboard and statistics feed the /rank command, and customize the reply message.
        </AlertDescription>
      </Alert>

      <div className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Access</CardTitle>
            <CardDescription>
              Control whether users can check other players
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-3">
              <Switch checked={onlyAllowMe} onCheckedChange={setOnlyAllowMe} />
              <div className="space-y-0.5">
                <Label>Only allow /rank me</Label>
                <p className="text-xs text-muted-foreground">
                  If enabled, users can only view their own ranking.
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Data Source</CardTitle>
            <CardDescription>
              Choose which leaderboard and statistics to use
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="leaderboardId">Leaderboard ID</Label>
              <Input
                id="leaderboardId"
                value={leaderboardId}
                onChange={(e) => setLeaderboardId(e.target.value)}
                placeholder="e.g., weekly-ranking"
              />
              <p className="text-xs text-muted-foreground">
                The leaderboard code from AGS Leaderboard service
              </p>
            </div>

            <div className="space-y-2">
              <Label htmlFor="statisticKeys">Statistic Keys</Label>
              <Input
                id="statisticKeys"
                value={statisticKeysInput}
                onChange={(e) => setStatisticKeysInput(e.target.value)}
                placeholder="mmr, kda, prestige_level"
              />
              <p className="text-xs text-muted-foreground">
                Comma-separated stat codes from AGS Statistics
              </p>
            </div>
          </CardContent>
        </Card>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Message Template</CardTitle>
              <CardDescription>
                Build the response shown to players
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="botMessage">Bot Message</Label>
                <textarea
                  id="botMessage"
                  value={botMessage}
                  onChange={(e) => setBotMessage(e.target.value)}
                  placeholder={defaultTemplate}
                  className="flex min-h-[140px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                />
              </div>

              <div className="space-y-2">
                <Label>Variables you can use</Label>
                <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                  <code className="rounded bg-muted px-2 py-1">${'{user}'}</code>
                  <code className="rounded bg-muted px-2 py-1">${'{rank}'}</code>
                  <code className="rounded bg-muted px-2 py-1">${'{<stat_key>}'}</code>
                </div>
                <p className="text-xs text-muted-foreground">
                  Each stat key you configure becomes available as its own variable.
                </p>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Preview</CardTitle>
              <CardDescription>
                Live preview based on your template
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="bg-[#2b2d31] text-white rounded-lg p-4 font-sans text-sm">
                <div className="text-[#b5bac1] whitespace-pre-wrap">
                  {previewMessage}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="flex justify-end">
          <Button onClick={handleSave} disabled={updateConfig.isPending}>
            <Save className="h-4 w-4 mr-2" />
            {updateConfig.isPending ? 'Saving...' : 'Save Configuration'}
          </Button>
        </div>
      </div>
    </div>
  );
}
