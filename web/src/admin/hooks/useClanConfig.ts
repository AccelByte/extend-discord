import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  getClanConfig,
  updateClanConfig,
  type ClanConfig,
} from '@/lib/adminApi';

export function useClanConfig() {
  return useQuery({
    queryKey: ['clanConfig'],
    queryFn: getClanConfig,
    staleTime: 60 * 1000,
  });
}

export function useUpdateClanConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: ClanConfig) => updateClanConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['clanConfig'] });
    },
  });
}
