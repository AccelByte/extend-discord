import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import { useConfig } from '../hooks/useConfig';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { AlertCircle, Info } from 'lucide-react';

export default function GeneralConfig() {
  const { data: config, isLoading, error } = useConfig();

  if (isLoading) {
    return (
      <div>
        <PageHeader
          title="General Configuration"
          description="Configure Discord guild and namespace settings"
        />
        <LoadingState message="Loading configuration..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader
          title="General Configuration"
          description="Configure Discord guild and namespace settings"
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
        title="General Configuration"
        description="Configure Discord guild and namespace settings"
      />

      <Alert className="mb-6">
        <Info className="h-4 w-4" />
        <AlertDescription>
          These settings are configured via environment variables and cannot be changed from this interface.
          To modify them, update the environment configuration and restart the service.
        </AlertDescription>
      </Alert>

      <div className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Discord Settings</CardTitle>
            <CardDescription>
              The configured Discord server for role management
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="guildId">Guild ID</Label>
              <Input
                id="guildId"
                value={config?.guildId || ''}
                readOnly
                className="bg-muted"
              />
              <p className="text-xs text-muted-foreground">
                The Discord server where roles will be managed
              </p>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>AccelByte Settings</CardTitle>
            <CardDescription>
              The configured AccelByte namespace
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="namespace">Namespace</Label>
              <Input
                id="namespace"
                value={config?.namespace || ''}
                readOnly
                className="bg-muted"
              />
              <p className="text-xs text-muted-foreground">
                AccelByte namespace for entitlement checks
              </p>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
