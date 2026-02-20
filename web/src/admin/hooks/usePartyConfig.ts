import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  getPartyConfig,
  updatePartyConfig,
  type PartyConfig,
} from '@/lib/adminApi';

export function usePartyConfig() {
  return useQuery({
    queryKey: ['partyConfig'],
    queryFn: getPartyConfig,
    staleTime: 60 * 1000,
  });
}

export function useUpdatePartyConfig() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (config: PartyConfig) => updatePartyConfig(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['partyConfig'] });
    },
  });
}
