import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  getLeaderboardPostConfig,
  updateLeaderboardPostConfig,
  type LeaderboardPostConfig,
} from '@/lib/adminApi';

export function useLeaderboardPostConfig() {
  return useQuery({
    queryKey: ['leaderboardPostConfig'],
    queryFn: getLeaderboardPostConfig,
    staleTime: 60 * 1000, // 1 minute
  });
}

export function useUpdateLeaderboardPostConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: LeaderboardPostConfig) => updateLeaderboardPostConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['leaderboardPostConfig'] });
    },
  });
}
