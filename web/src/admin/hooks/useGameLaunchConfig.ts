import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  getGameLaunchConfig,
  updateGameLaunchConfig,
  type GameLaunchConfig,
} from '@/lib/adminApi';

export function useGameLaunchConfig() {
  return useQuery({
    queryKey: ['gameLaunchConfig'],
    queryFn: getGameLaunchConfig,
    staleTime: 60 * 1000,
  });
}

export function useUpdateGameLaunchConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: GameLaunchConfig) => updateGameLaunchConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['gameLaunchConfig'] });
    },
  });
}
