import { useSearchParams } from 'react-router-dom'
import { CheckCircle2 } from 'lucide-react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'

export default function Success() {
  const [searchParams] = useSearchParams()
  const discordId = searchParams.get('discord_id') || ''
  const displayName = searchParams.get('display_name') || ''

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center">
          <div className="flex justify-center mb-4">
            <div className="rounded-full bg-green-100 p-3 dark:bg-green-900">
              <CheckCircle2 className="h-12 w-12 text-green-600 dark:text-green-400" />
            </div>
          </div>
          <h1 className="text-3xl font-bold tracking-tight">Successfully Linked!</h1>
          <p className="text-muted-foreground mt-2">
            Your accounts are now connected
          </p>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="text-center">Account Details</CardTitle>
            <CardDescription className="text-center">
              Your Discord account has been linked to your game account
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <Alert variant="success">
              <AlertDescription>
                <div className="space-y-2">
                  {discordId && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">Discord ID:</span>
                      <span className="font-medium">{discordId}</span>
                    </div>
                  )}
                  {displayName && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">Game Account:</span>
                      <span className="font-medium">{displayName}</span>
                    </div>
                  )}
                </div>
              </AlertDescription>
            </Alert>

            <p className="text-center text-sm text-muted-foreground">
              You can now close this window and return to Discord.
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
