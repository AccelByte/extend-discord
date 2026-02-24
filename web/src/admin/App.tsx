import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';
import { Toaster } from '@/components/ui/sonner';
import AuthGuard from './components/AuthGuard';
import AppShell from './components/layout/AppShell';
import Dashboard from './pages/Dashboard';
import GeneralConfig from './pages/GeneralConfig';
import RoleMappings from './pages/RoleMappings';
import LeaderboardPostConfig from './pages/LeaderboardPostConfig';
import RankConfig from './pages/RankConfig';
import MatchConfig from './pages/MatchConfig';
import PartyConfig from './pages/PartyConfig';
import ClanConfig from './pages/ClanConfig';
import { getBasePath } from '../lib/basePath';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60, // 1 minute
      retry: 1,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter basename={getBasePath()}>
        <AuthGuard>
          <AppShell>
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/config/general" element={<GeneralConfig />} />
              <Route path="/config/role-mappings" element={<RoleMappings />} />
              <Route path="/config/leaderboard-post" element={<LeaderboardPostConfig />} />
              <Route path="/config/rank" element={<RankConfig />} />
              <Route path="/config/match" element={<MatchConfig />} />
              <Route path="/config/party" element={<PartyConfig />} />
              <Route path="/config/clan" element={<ClanConfig />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </AppShell>
        </AuthGuard>
      </BrowserRouter>
      <Toaster richColors position="top-right" />
      <ReactQueryDevtools initialIsOpen={false} />
    </QueryClientProvider>
  );
}

export default App;
