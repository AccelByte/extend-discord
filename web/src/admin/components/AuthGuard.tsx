import { useEffect, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { checkAuth } from '@/lib/adminApi';
import type { AuthCheckResponse } from '@/lib/adminApi';
import LoginPrompt from '../pages/LoginPrompt';

interface AuthGuardProps {
  children: React.ReactNode;
}

type AuthState = 'loading' | 'authenticated' | 'unauthenticated';

export default function AuthGuard({ children }: AuthGuardProps) {
  const [authState, setAuthState] = useState<AuthState>('loading');
  const [authResponse, setAuthResponse] = useState<AuthCheckResponse | null>(null);

  useEffect(() => {
    checkAuth()
      .then((response) => {
        setAuthResponse(response);
        if (response.authenticated) {
          setAuthState('authenticated');
        } else {
          setAuthState('unauthenticated');
        }
      })
      .catch((error) => {
        console.error('Auth check failed:', error);
        setAuthState('unauthenticated');
        setAuthResponse({
          authenticated: false,
          reason: 'not_logged_in',
          message: 'Failed to check authentication status',
        });
      });
  }, []);

  if (authState === 'loading') {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-4">
          <Loader2 className="h-8 w-8 animate-spin mx-auto text-muted-foreground" />
          <p className="text-muted-foreground">Checking authentication...</p>
        </div>
      </div>
    );
  }

  if (authState === 'unauthenticated') {
    return <LoginPrompt response={authResponse} />;
  }

  return <>{children}</>;
}
