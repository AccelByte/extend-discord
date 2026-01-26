import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  getMatchConfig,
  updateMatchConfig,
  type MatchConfig,
} from '@/lib/adminApi';

export function useMatchConfig() {
  return useQuery({
    queryKey: ['matchConfig'],
    queryFn: getMatchConfig,
    staleTime: 60 * 1000,
  });
}

export function useUpdateMatchConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: MatchConfig) => updateMatchConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['matchConfig'] });
    },
  });
}
