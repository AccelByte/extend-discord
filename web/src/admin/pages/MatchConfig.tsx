import { useEffect, useState } from 'react';
import { toast } from 'sonner';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { useMatchConfig, useUpdateMatchConfig } from '../hooks/useMatchConfig';
import { useGameLaunchConfig, useUpdateGameLaunchConfig } from '../hooks/useGameLaunchConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Switch } from '@/components/ui/switch';
import {
  AlertCircle,
  Info,
  Save,
  Users,
  Swords,
  Gamepad2,
  Plus,
  Trash2,
} from 'lucide-react';

export default function MatchConfig() {
  const { data: matchConfig, isLoading: matchLoading, error: matchError } = useMatchConfig();
  const { data: gameLaunchConfig, isLoading: gameLaunchLoading, error: gameLaunchError } = useGameLaunchConfig();
  const updateMatchConfig = useUpdateMatchConfig();
  const updateGameLaunchConfig = useUpdateGameLaunchConfig();

  // Match config state
  const [partyConfigurationName, setPartyConfigurationName] = useState('');
  const [versusConfigurationName, setVersusConfigurationName] = useState('');

  // Game launch config state
  const [launchCommands, setLaunchCommands] = useState<
    Array<{ id: string; key: string; value: string }>
  >([{ id: crypto.randomUUID(), key: '', value: '' }]);
  const [gameLaunchEnabled, setGameLaunchEnabled] = useState(false);

  useEffect(() => {
    if (matchConfig) {
      setPartyConfigurationName(matchConfig.partyConfigurationName || '');
      setVersusConfigurationName(matchConfig.versusConfigurationName || '');
    }
  }, [matchConfig]);

  useEffect(() => {
    if (gameLaunchConfig) {
      const entries = Object.entries(gameLaunchConfig.launchCommands || {}).map(([key, value]) => ({
        id: crypto.randomUUID(),
        key,
        value,
      }));
      setLaunchCommands(
        entries.length > 0 ? entries : [{ id: crypto.randomUUID(), key: '', value: '' }]
      );
      setGameLaunchEnabled(gameLaunchConfig.enabled || false);
    }
  }, [gameLaunchConfig]);

  const handleSaveMatch = async () => {
    try {
      await updateMatchConfig.mutateAsync({
        partyConfigurationName: partyConfigurationName.trim(),
        versusConfigurationName: versusConfigurationName.trim(),
      });
      toast.success('Session configuration saved');
    } catch (err) {
      toast.error('Failed to save configuration');
    }
  };

  const handleAddLaunchCommand = () => {
    setLaunchCommands((prev) => [...prev, { id: crypto.randomUUID(), key: '', value: '' }]);
  };

  const handleRemoveLaunchCommand = (index: number) => {
    setLaunchCommands((prev) => prev.filter((_, i) => i !== index));
  };

  const handleLaunchCommandChange = (
    index: number,
    field: 'key' | 'value',
    value: string
  ) => {
    setLaunchCommands((prev) =>
      prev.map((entry, i) => (i === index ? { ...entry, [field]: value } : entry))
    );
  };

  const handleSaveGameLaunch = async () => {
    const payload = launchCommands.reduce<Record<string, string>>((acc, entry) => {
      const key = entry.key.trim();
      const value = entry.value.trim();
      if (key && value) {
        acc[key] = value;
      }
      return acc;
    }, {});

    if (gameLaunchEnabled && Object.keys(payload).length === 0) {
      toast.error('At least one launch command is required when enabled');
      return;
    }

    try {
      await updateGameLaunchConfig.mutateAsync({
        launchCommands: payload,
        enabled: gameLaunchEnabled,
      });
      toast.success('Game launch configuration saved');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to save configuration';
      toast.error(message);
    }
  };

  const isLoading = matchLoading || gameLaunchLoading;
  const error = matchError || gameLaunchError;

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="Session Configuration"
          description="Configure session templates for Discord commands"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="Session Configuration"
          description="Configure session templates for Discord commands"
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
        title="Session Configuration"
        description="Configure session templates for Discord commands"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          Configure the AGS session templates used by Discord commands.
          These templates are created in the AGS Admin Portal and define session settings like joinability, team size, and player limits.
        </AlertDescription>
      </Alert>

      <Tabs defaultValue="session" className="space-y-6">
        <TabsList>
          <TabsTrigger value="session">Session</TabsTrigger>
          <TabsTrigger value="game-launch">Game Launch</TabsTrigger>
        </TabsList>

        {/* Session Tab */}
        <TabsContent value="session" className="space-y-6">
          {/* Versus Command Section */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Swords className="h-5 w-5" />
                Versus Command (/versus)
              </CardTitle>
              <CardDescription>
                1v1 challenge sessions between two players
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="versusConfigurationName">Session Configuration Name</Label>
                <Input
                  id="versusConfigurationName"
                  value={versusConfigurationName}
                  onChange={(e) => setVersusConfigurationName(e.target.value)}
                  placeholder="e.g., versus-1v1"
                />
                <p className="text-xs text-muted-foreground">
                  The session configuration template for /versus command.
                  Typically configured for 2 players (1v1 matches).
                </p>
              </div>
            </CardContent>
          </Card>

          {/* Match Command Section */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Users className="h-5 w-5" />
                Match Command (/match)
              </CardTitle>
              <CardDescription>
                Admin-created multi-team matches with party support
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              <div className="space-y-2">
                <Label htmlFor="partyConfigurationName">Session Configuration Name</Label>
                <Input
                  id="partyConfigurationName"
                  value={partyConfigurationName}
                  onChange={(e) => setPartyConfigurationName(e.target.value)}
                  placeholder="e.g., match-session"
                />
                <p className="text-xs text-muted-foreground">
                  The session configuration template for /match command.
                  Each user's party members are automatically included as a team.
                </p>
              </div>

              <div className="border-t pt-4">
                <h4 className="text-sm font-medium mb-3">How /match Works</h4>
                <ol className="list-decimal list-inside space-y-2 text-sm text-muted-foreground">
                  <li>Admin runs <code className="rounded bg-muted px-1 py-0.5">/match @UserA @UserB @UserC...</code> (up to 10 users)</li>
                  <li>System validates all specified users have linked AGS accounts</li>
                  <li>For each user, system queries their current AGS party</li>
                  <li>Each user's <strong>entire party</strong> becomes a team (solo users become solo teams)</li>
                  <li>If two specified users are in the same party — error (can't create duplicate teams)</li>
                  <li>Game session is created with all teams</li>
                  <li>All players are notified to open their game and join</li>
                </ol>

                <div className="mt-4 p-3 bg-muted rounded-md">
                  <p className="text-sm font-medium mb-2">Example:</p>
                  <p className="text-xs text-muted-foreground">
                    <code>/match @Alice @Bob</code><br/>
                    • Alice is in a party with Carol and Dave<br/>
                    • Bob is solo<br/>
                    <br/>
                    Result: Team 1 (Alice, Carol, Dave) vs Team 2 (Bob)
                  </p>
                </div>
              </div>
            </CardContent>
          </Card>

          <div className="flex justify-end">
            <Button onClick={handleSaveMatch} disabled={updateMatchConfig.isPending}>
              <Save className="h-4 w-4 mr-2" />
              {updateMatchConfig.isPending ? 'Saving...' : 'Save Session Config'}
            </Button>
          </div>
        </TabsContent>

        {/* Game Launch Tab */}
        <TabsContent value="game-launch" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Gamepad2 className="h-5 w-5" />
                Launch Game Button
              </CardTitle>
              <CardDescription>
                Configure the "Launch Game" button shown after accepting invites
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              <div className="flex items-center gap-3">
                <Switch
                  id="gameLaunchEnabled"
                  checked={gameLaunchEnabled}
                  onCheckedChange={setGameLaunchEnabled}
                />
                <div className="space-y-0.5">
                  <Label htmlFor="gameLaunchEnabled">Enable Launch Game Button</Label>
                  <p className="text-xs text-muted-foreground">
                    When enabled, a "Launch Game" button appears after accepting party/versus invites and in match notifications.
                  </p>
                </div>
              </div>

              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <div className="space-y-1">
                    <Label>Launch Commands</Label>
                    <p className="text-xs text-muted-foreground">
                      Each key becomes a button labeled "Launch from &lt;Key&gt;".
                    </p>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleAddLaunchCommand}
                    disabled={!gameLaunchEnabled}
                  >
                    <Plus className="h-4 w-4 mr-2" />
                    Add Command
                  </Button>
                </div>

                <div className="space-y-4">
                  {launchCommands.map((entry, index) => (
                    <div
                      key={entry.id}
                      className="grid gap-3 md:grid-cols-[160px_1fr_auto] items-end"
                    >
                      <div className="space-y-2">
                        <Label htmlFor={`launchKey-${index}`}>Key</Label>
                        <Input
                          id={`launchKey-${index}`}
                          value={entry.key}
                          onChange={(e) => handleLaunchCommandChange(index, 'key', e.target.value)}
                          placeholder="launcher"
                          disabled={!gameLaunchEnabled}
                        />
                      </div>
                      <div className="space-y-2">
                        <Label htmlFor={`launchValue-${index}`}>Launch Command</Label>
                        <Input
                          id={`launchValue-${index}`}
                          value={entry.value}
                          onChange={(e) => handleLaunchCommandChange(index, 'value', e.target.value)}
                          placeholder="protocol://path"
                          disabled={!gameLaunchEnabled}
                        />
                      </div>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleRemoveLaunchCommand(index)}
                        disabled={!gameLaunchEnabled || launchCommands.length <= 1}
                        aria-label="Remove launch command"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  ))}
                </div>
              </div>

              <Alert>
                <Info className="h-4 w-4" />
                <AlertDescription>
                  Buttons use the redirect endpoint at <code className="rounded bg-muted px-1 py-0.5">/launch_game?key=&lt;key&gt;</code>.
                  The service builds the full URL using <code className="rounded bg-muted px-1 py-0.5">AB_BASE_URL</code> + <code className="rounded bg-muted px-1 py-0.5">BASE_PATH</code>.
                </AlertDescription>
              </Alert>

              <div className="border-t pt-4">
                <h4 className="text-sm font-medium mb-3">Examples</h4>
                <ul className="space-y-2 text-sm text-muted-foreground">
                  <li>
                    <code className="rounded bg-muted px-1.5 py-0.5">steam</code>
                    <span className="ml-2">→</span>
                    <code className="rounded bg-muted px-1.5 py-0.5 ml-2">steam://run/480</code>
                  </li>
                  <li>
                    <code className="rounded bg-muted px-1.5 py-0.5">epic</code>
                    <span className="ml-2">→</span>
                    <code className="rounded bg-muted px-1.5 py-0.5 ml-2">com.epicgames.launcher://apps/your-app</code>
                  </li>
                </ul>
              </div>

              <div className="border-t pt-4">
                <h4 className="text-sm font-medium mb-3">Where the Button Appears</h4>
                <ul className="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                  <li>After accepting a versus challenge (<code>/versus</code>) — both players</li>
                  <li>When a match is created (<code>/match</code>) — DM sent to each player</li>
                </ul>
              </div>
            </CardContent>
          </Card>

          <div className="flex justify-end">
            <Button onClick={handleSaveGameLaunch} disabled={updateGameLaunchConfig.isPending}>
              <Save className="h-4 w-4 mr-2" />
              {updateGameLaunchConfig.isPending ? 'Saving...' : 'Save Game Launch Config'}
            </Button>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}
