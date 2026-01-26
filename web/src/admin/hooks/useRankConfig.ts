import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  getRankConfig,
  updateRankConfig,
  type RankConfig,
} from '@/lib/adminApi';

export function useRankConfig() {
  return useQuery({
    queryKey: ['rankConfig'],
    queryFn: getRankConfig,
    staleTime: 60 * 1000,
  });
}

export function useUpdateRankConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: RankConfig) => updateRankConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['rankConfig'] });
    },
  });
}
