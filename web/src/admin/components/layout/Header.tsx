import UserMenu from './UserMenu';
import type { User } from '@/lib/adminApi';

interface HeaderProps {
  user: User | null;
}

export default function Header({ user }: HeaderProps) {
  return (
    <header className="h-14 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60 flex items-center justify-between px-6">
      <div>
        <h1 className="text-lg font-semibold">AccelByte Discord Integration</h1>
      </div>
      <div className="flex items-center gap-4">
        {user && <UserMenu user={user} />}
      </div>
    </header>
  );
}
