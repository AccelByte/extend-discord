import { useSearchParams, Link } from 'react-router-dom'
import { XCircle, RefreshCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'

export default function ErrorPage() {
  const [searchParams] = useSearchParams()
  const message = searchParams.get('message') || 'An unexpected error occurred'
  const token = searchParams.get('token')

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center">
          <div className="flex justify-center mb-4">
            <div className="rounded-full bg-red-100 p-3 dark:bg-red-900">
              <XCircle className="h-12 w-12 text-red-600 dark:text-red-400" />
            </div>
          </div>
          <h1 className="text-3xl font-bold tracking-tight">Something went wrong</h1>
          <p className="text-muted-foreground mt-2">
            We couldn't complete the linking process
          </p>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="text-center">Error Details</CardTitle>
            <CardDescription className="text-center">
              Please try again or contact support if the problem persists
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <Alert variant="destructive">
              <AlertDescription>{message}</AlertDescription>
            </Alert>

            {token && (
              <Link to={`/connect?token=${token}`}>
                <Button className="w-full">
                  <RefreshCw className="mr-2 h-4 w-4" />
                  Try Again
                </Button>
              </Link>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
