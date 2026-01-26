import { ExternalLink, RefreshCw, ShieldX } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import type { AuthCheckResponse } from '@/lib/adminApi';

interface LoginPromptProps {
  response: AuthCheckResponse | null;
}

export default function LoginPrompt({ response }: LoginPromptProps) {
  const handleRefresh = () => {
    window.location.reload();
  };

  const loginUrl = response?.loginUrl || 'https://prod.gamingservices.accelbyte.io/admin/';

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center">
          <h1 className="text-3xl font-bold tracking-tight">Admin Access Required</h1>
          <p className="text-muted-foreground mt-2">
            Discord Integration Admin Portal
          </p>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldX className="h-5 w-5" />
              Authentication Required
            </CardTitle>
            <CardDescription>
              {response?.reason === 'no_permission'
                ? 'You do not have permission to access this page'
                : 'Please log in to access the admin portal'}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {response?.message && (
              <Alert variant={response.reason === 'no_permission' ? 'destructive' : 'default'}>
                <AlertDescription>{response.message}</AlertDescription>
              </Alert>
            )}

            {response?.reason === 'not_logged_in' && (
              <>
                <div className="text-sm text-muted-foreground">
                  <p className="mb-2">To access the admin portal:</p>
                  <ol className="list-decimal list-inside space-y-1">
                    <li>Click the button below to open AccelByte Admin Portal</li>
                    <li>Log in with your admin credentials</li>
                    <li>Return here and click "Refresh" to continue</li>
                  </ol>
                </div>

                <div className="flex flex-col gap-2">
                  <Button asChild className="w-full">
                    <a href={loginUrl} target="_blank" rel="noopener noreferrer">
                      <ExternalLink className="mr-2 h-4 w-4" />
                      Open Admin Portal
                    </a>
                  </Button>

                  <Button variant="outline" onClick={handleRefresh} className="w-full">
                    <RefreshCw className="mr-2 h-4 w-4" />
                    Refresh after login
                  </Button>
                </div>
              </>
            )}

            {response?.reason === 'no_permission' && (
              <div className="text-sm text-muted-foreground">
                <p>
                  Your account does not have the required Studio Admin role.
                  Please contact your administrator for access.
                </p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
