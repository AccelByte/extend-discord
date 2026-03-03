import { useEffect, useState } from 'react';
import { toast } from 'sonner';
import { AlertCircle, Info, Save, Users } from 'lucide-react';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { usePartyConfig, useUpdatePartyConfig } from '../hooks/usePartyConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Switch } from '@/components/ui/switch';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

export default function PartyConfig() {
  const { data: partyConfig, isLoading, error } = usePartyConfig();
  const updatePartyConfig = useUpdatePartyConfig();

  const [enabled, setEnabled] = useState(false);
  const [sessionTemplateName, setSessionTemplateName] = useState('');
  const [voiceChannelCategory, setVoiceChannelCategory] = useState('');
  const [cleanupIntervalSeconds, setCleanupIntervalSeconds] = useState(0);

  useEffect(() => {
    if (partyConfig) {
      setEnabled(Boolean(partyConfig.enabled));
      setSessionTemplateName(partyConfig.sessionTemplateName || '');
      setVoiceChannelCategory(partyConfig.voiceChannelCategory || '');
      setCleanupIntervalSeconds(partyConfig.cleanupIntervalSeconds || 0);
    }
  }, [partyConfig]);

  const handleSave = async () => {
    const trimmedSessionTemplateName = sessionTemplateName.trim();
    const trimmedVoiceChannelCategory = voiceChannelCategory.trim();

    if (!trimmedSessionTemplateName || !trimmedVoiceChannelCategory) {
      toast.error('Session template name and voice channel category are required');
      return;
    }

    try {
      await updatePartyConfig.mutateAsync({
        enabled,
        sessionTemplateName: trimmedSessionTemplateName,
        voiceChannelCategory: trimmedVoiceChannelCategory,
        cleanupIntervalSeconds,
      });
      toast.success('Party configuration saved');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to save configuration';
      toast.error(message);
    }
  };

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="Party Configuration"
          description="Configure /create-party command behavior"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="Party Configuration"
          description="Configure /create-party command behavior"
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
        title="Party Configuration"
        description="Configure /create-party command behavior"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          All fields are required. The service rejects empty session template name
          or voice channel category.
        </AlertDescription>
      </Alert>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Users className="h-5 w-5" />
            Create Party Command (/create-party)
          </CardTitle>
          <CardDescription>
            Control availability and required templates for party creation
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <div className="flex items-center gap-3">
            <Switch id="partyEnabled" checked={enabled} onCheckedChange={setEnabled} />
            <div className="space-y-0.5">
              <Label htmlFor="partyEnabled">Enable /create-party command</Label>
              <p className="text-xs text-muted-foreground">
                Turn this off to disable the command while keeping configuration stored.
              </p>
            </div>
          </div>

          <div className="space-y-2">
            <Label htmlFor="sessionTemplateName">Session Template Name</Label>
            <Input
              id="sessionTemplateName"
              value={sessionTemplateName}
              onChange={(e) => setSessionTemplateName(e.target.value)}
              placeholder="e.g., party-standard"
            />
            <p className="text-xs text-muted-foreground">
              AGS session template used when creating a party.
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="voiceChannelCategory">Voice Channel Category</Label>
            <Input
              id="voiceChannelCategory"
              value={voiceChannelCategory}
              onChange={(e) => setVoiceChannelCategory(e.target.value)}
              placeholder="e.g., Parties"
            />
            <p className="text-xs text-muted-foreground">
              Discord category where the party voice channel is created.
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="cleanupIntervalSeconds">Cleanup Interval (seconds)</Label>
            <Input
              id="cleanupIntervalSeconds"
              type="number"
              min={10}
              value={cleanupIntervalSeconds || ''}
              onChange={(e) => setCleanupIntervalSeconds(Number(e.target.value) || 0)}
              placeholder="30"
            />
            <p className="text-xs text-muted-foreground">
              How often the party validator checks for disbanded parties. Minimum 10 seconds, default 30 if left empty.
            </p>
          </div>

          <div className="flex justify-end">
            <Button onClick={handleSave} disabled={updatePartyConfig.isPending}>
              <Save className="h-4 w-4 mr-2" />
              {updatePartyConfig.isPending ? 'Saving...' : 'Save Party Config'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
