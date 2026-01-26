import { useNavigate, useSearchParams } from 'react-router-dom'
import { UserPlus, LogIn } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'

export default function Connect() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const token = searchParams.get('token') || ''
  const discordId = searchParams.get('discord_id') || ''

  if (!token) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background p-4">
        <Card className="w-full max-w-md">
          <CardHeader>
            <CardTitle className="text-center text-destructive">Invalid Link</CardTitle>
          </CardHeader>
          <CardContent>
            <Alert variant="destructive">
              <AlertDescription>
                Missing linking token. Please use the /link command in Discord to get a valid link.
              </AlertDescription>
            </Alert>
          </CardContent>
        </Card>
      </div>
    )
  }

  const handleCreateAccount = () => {
    navigate(`/register?token=${encodeURIComponent(token)}&discord_id=${encodeURIComponent(discordId)}`)
  }

  const handleLogin = () => {
    navigate(`/login?token=${encodeURIComponent(token)}&discord_id=${encodeURIComponent(discordId)}`)
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <div className="w-full max-w-2xl space-y-6">
        <div className="text-center">
          <h1 className="text-3xl font-bold tracking-tight">Link Your Account</h1>
          <p className="text-muted-foreground mt-2">
            Connect your Discord account to your game account
          </p>
        </div>

        <Card>
          <CardHeader className="text-center">
            <CardTitle>Discord Account</CardTitle>
            <CardDescription>
              Your Discord account is not linked to any game account.
              <br />
              Choose an option below to get started:
            </CardDescription>
          </CardHeader>
        </Card>

        <div className="grid gap-4 md:grid-cols-2">
          <Card className="hover:border-primary/50 transition-colors">
            <CardHeader>
              <div className="flex items-center gap-2">
                <UserPlus className="h-5 w-5 text-primary" />
                <CardTitle className="text-lg">I'm new here</CardTitle>
              </div>
              <CardDescription>
                Create a new game account linked to your Discord
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button className="w-full" onClick={handleCreateAccount}>
                Create Account
              </Button>
            </CardContent>
          </Card>

          <Card className="hover:border-primary/50 transition-colors">
            <CardHeader>
              <div className="flex items-center gap-2">
                <LogIn className="h-5 w-5 text-primary" />
                <CardTitle className="text-lg">I have an account</CardTitle>
              </div>
              <CardDescription>
                Login to link your existing game account
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button className="w-full" variant="outline" onClick={handleLogin}>
                Login & Link
              </Button>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
