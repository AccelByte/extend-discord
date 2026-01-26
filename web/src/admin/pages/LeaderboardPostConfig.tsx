import { useState, useEffect } from 'react';
import { toast } from 'sonner';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { useLeaderboardPostConfig, useUpdateLeaderboardPostConfig } from '../hooks/useLeaderboardPostConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { AlertCircle, Info, Save } from 'lucide-react';

export default function LeaderboardPostConfig() {
  const { data: config, isLoading, error } = useLeaderboardPostConfig();
  const updateConfig = useUpdateLeaderboardPostConfig();

  const [leaderboardId, setLeaderboardId] = useState('');
  const [cycleId, setCycleId] = useState('');
  const [channelId, setChannelId] = useState('');
  const [topN, setTopN] = useState(10);
  const [embedTitle, setEmbedTitle] = useState('');
  const [embedColor, setEmbedColor] = useState('#5865F2');
  const [entryFormat, setEntryFormat] = useState('');
  const [mentionLinked, setMentionLinked] = useState(false);
  const [headerText, setHeaderText] = useState('');
  const [footerText, setFooterText] = useState('');
  const [useCodeBlock, setUseCodeBlock] = useState(false);

  // Load config into state when data is fetched
  useEffect(() => {
    if (config) {
      setLeaderboardId(config.leaderboardId || '');
      setCycleId(config.cycleId || '');
      setChannelId(config.channelId || '');
      setTopN(config.topN || 10);
      setEmbedTitle(config.embedTitle || '');
      if (config.embedColor) {
        setEmbedColor('#' + config.embedColor.toString(16).padStart(6, '0'));
      }
      setEntryFormat(config.entryFormat || '');
      setMentionLinked(config.mentionLinked || false);
      setHeaderText(config.headerText || '');
      setFooterText(config.footerText || '');
      setUseCodeBlock(config.useCodeBlock || false);
    }
  }, [config]);

  const handleSave = async () => {
    if (topN < 1 || topN > 50) {
      toast.error('Top N must be between 1 and 50');
      return;
    }

    const colorInt = parseInt(embedColor.replace('#', ''), 16);

    try {
      await updateConfig.mutateAsync({
        leaderboardId,
        cycleId: cycleId || undefined,
        channelId,
        topN,
        embedTitle,
        embedColor: colorInt,
        entryFormat,
        mentionLinked,
        headerText,
        footerText,
        useCodeBlock,
      });
      toast.success('Leaderboard post configuration saved');
    } catch (err) {
      toast.error('Failed to save configuration');
    }
  };

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="Leaderboard Post"
          description="Configure scheduled leaderboard posts to Discord"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="Leaderboard Post"
          description="Configure scheduled leaderboard posts to Discord"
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
        title="Leaderboard Post"
        description="Configure scheduled leaderboard posts to Discord"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          Configure how leaderboard rankings are posted to Discord when triggered by the AGS Task Scheduler.
        </AlertDescription>
      </Alert>

      <div className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Leaderboard Settings</CardTitle>
            <CardDescription>
              Configure which leaderboard to display and how many entries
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
              <Label htmlFor="cycleId">Cycle ID</Label>
              <Input
                id="cycleId"
                value={cycleId}
                onChange={(e) => setCycleId(e.target.value)}
                placeholder="Leave empty for all-time rankings"
              />
              <p className="text-xs text-muted-foreground">
                If set, fetches rankings for this cycle instead of all-time. Get the cycle ID from AGS Leaderboard service.
              </p>
            </div>

            <div className="space-y-2">
              <Label htmlFor="topN">Number of Entries</Label>
              <Input
                id="topN"
                type="number"
                min={1}
                max={50}
                value={topN}
                onChange={(e) => setTopN(parseInt(e.target.value) || 10)}
              />
              <p className="text-xs text-muted-foreground">
                How many top players to display (1-50)
              </p>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Discord Settings</CardTitle>
            <CardDescription>
              Configure the Discord channel and embed appearance
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="channelId">Channel ID</Label>
              <Input
                id="channelId"
                value={channelId}
                onChange={(e) => setChannelId(e.target.value)}
                placeholder="e.g., 1234567890123456789"
              />
              <p className="text-xs text-muted-foreground">
                Right-click the channel and select "Copy Channel ID" (requires Developer Mode)
              </p>
            </div>

            <div className="space-y-2">
              <Label htmlFor="embedTitle">Embed Title</Label>
              <Input
                id="embedTitle"
                value={embedTitle}
                onChange={(e) => setEmbedTitle(e.target.value)}
                placeholder="e.g., Weekly Leaderboard"
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="embedColor">Embed Color</Label>
              <div className="flex gap-2 items-center">
                <Input
                  id="embedColor"
                  type="color"
                  value={embedColor}
                  onChange={(e) => setEmbedColor(e.target.value)}
                  className="w-16 h-10 p-1 cursor-pointer"
                />
                <Input
                  value={embedColor}
                  onChange={(e) => setEmbedColor(e.target.value)}
                  placeholder="#5865F2"
                  className="flex-1"
                />
              </div>
            </div>

            <div className="flex items-center gap-3">
              <Switch
                checked={mentionLinked}
                onCheckedChange={setMentionLinked}
              />
              <div className="space-y-0.5">
                <Label>Mention Linked Users</Label>
                <p className="text-xs text-muted-foreground">
                  @mention users who have linked their Discord account
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Message Format</CardTitle>
              <CardDescription>
                Customize how leaderboard entries are displayed
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center gap-3">
                <Switch
                  checked={useCodeBlock}
                  onCheckedChange={setUseCodeBlock}
                />
                <div className="space-y-0.5">
                  <Label>Use Code Block (Legacy)</Label>
                  <p className="text-xs text-muted-foreground">
                    Fixed table format with monospace font. Disables custom templates.
                  </p>
                </div>
              </div>

              <div className="space-y-2">
                <Label htmlFor="entryFormat">Entry Format Template</Label>
                <Input
                  id="entryFormat"
                  value={entryFormat}
                  onChange={(e) => setEntryFormat(e.target.value)}
                  placeholder="{rank}. {mention} - {score} pts"
                  disabled={useCodeBlock}
                />
                <p className="text-xs text-muted-foreground">
                  Placeholders: <code>{'{rank}'}</code>, <code>{'{mention}'}</code>, <code>{'{name}'}</code>, <code>{'{score}'}</code>
                </p>
              </div>

              <div className="space-y-2">
                <Label htmlFor="headerText">Header Text</Label>
                <Input
                  id="headerText"
                  value={headerText}
                  onChange={(e) => setHeaderText(e.target.value)}
                  placeholder="Optional text above the leaderboard"
                  disabled={useCodeBlock}
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="footerText">Footer Text</Label>
                <Input
                  id="footerText"
                  value={footerText}
                  onChange={(e) => setFooterText(e.target.value)}
                  placeholder="Optional footer text (replaces leaderboard ID)"
                />
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Preview</CardTitle>
              <CardDescription>
                {useCodeBlock ? 'Code block uses fixed table format' : 'Live preview based on your template'}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="bg-[#2b2d31] text-white rounded-lg p-4 font-sans text-sm">
                <div className="border-l-4 pl-3" style={{ borderColor: embedColor }}>
                  <div className="font-semibold mb-2">{embedTitle || 'Leaderboard Rankings'}</div>
                  {headerText && !useCodeBlock && (
                    <div className="text-[#b5bac1] mb-2">{headerText}</div>
                  )}
                  <div className="text-[#b5bac1] whitespace-pre-wrap">
                    {useCodeBlock ? (
                      <pre className="bg-[#1e1f22] p-2 rounded text-xs">
{`Rank Player               Score
------------------------------------
1    ${mentionLinked ? '@PlayerOne' : 'PlayerOne'}            15000
2    ${mentionLinked ? '@PlayerTwo' : 'PlayerTwo'}            12500
3    SomePlayer            8000`}
                      </pre>
                    ) : (
                      <div>
                        {[1, 2, 3].map((rank) => {
                          const names = ['PlayerOne', 'PlayerTwo', 'SomePlayer'];
                          const scores = [15000, 12500, 8000];
                          const linked = [true, true, false];
                          let line = entryFormat || '{rank}. {mention} - {score} pts';
                          const mention = mentionLinked && linked[rank-1]
                            ? `@${names[rank-1]}`
                            : names[rank-1];
                          line = line.replace('{rank}', String(rank));
                          line = line.replace('{mention}', mention);
                          line = line.replace('{name}', names[rank-1]);
                          line = line.replace('{score}', String(scores[rank-1]));
                          return <div key={rank}>{line}</div>;
                        })}
                      </div>
                    )}
                  </div>
                  <div className="text-xs text-[#949ba4] mt-2">
                    {footerText || (cycleId
                      ? `Leaderboard: ${leaderboardId || 'weekly-ranking'} | Cycle: ${cycleId}`
                      : `Leaderboard: ${leaderboardId || 'weekly-ranking'}`)}
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="flex justify-end">
          <Button
            onClick={handleSave}
            disabled={updateConfig.isPending}
          >
            <Save className="h-4 w-4 mr-2" />
            {updateConfig.isPending ? 'Saving...' : 'Save Configuration'}
          </Button>
        </div>
      </div>
    </div>
  );
}
