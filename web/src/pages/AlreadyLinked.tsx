import { useSearchParams } from 'react-router-dom'
import { Info } from 'lucide-react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'

export default function AlreadyLinked() {
  const [searchParams] = useSearchParams()
  const discordId = searchParams.get('discord_id') || ''
  const displayName = searchParams.get('display_name') || ''
  const userId = searchParams.get('user_id') || ''

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center">
          <div className="flex justify-center mb-4">
            <div className="rounded-full bg-blue-100 p-3 dark:bg-blue-900">
              <Info className="h-12 w-12 text-blue-600 dark:text-blue-400" />
            </div>
          </div>
          <h1 className="text-3xl font-bold tracking-tight">Already Linked</h1>
          <p className="text-muted-foreground mt-2">
            Your Discord account is already linked
          </p>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="text-center">Account Details</CardTitle>
            <CardDescription className="text-center">
              Your Discord account is already linked to a game account
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <Alert variant="info">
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
                  {userId && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">User ID:</span>
                      <span className="font-medium text-xs">{userId}</span>
                    </div>
                  )}
                </div>
              </AlertDescription>
            </Alert>

            <p className="text-center text-sm text-muted-foreground">
              If you need to link to a different account, please contact support.
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
