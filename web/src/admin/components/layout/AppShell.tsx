import { useEffect, useState } from 'react';
import Sidebar from './Sidebar';
import Header from './Header';
import { checkAuth } from '@/lib/adminApi';
import type { User } from '@/lib/adminApi';

interface AppShellProps {
  children: React.ReactNode;
}

export default function AppShell({ children }: AppShellProps) {
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    checkAuth().then((response) => {
      if (response.authenticated && response.user) {
        setUser(response.user);
      }
    });
  }, []);

  return (
    <div className="min-h-screen bg-background flex">
      <Sidebar />
      <div className="flex-1 flex flex-col">
        <Header user={user} />
        <main className="flex-1 p-6 overflow-auto">{children}</main>
      </div>
    </div>
  );
}
