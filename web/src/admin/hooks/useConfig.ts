import { useQuery } from '@tanstack/react-query';
import { getConfig } from '@/lib/adminApi';

export function useConfig() {
  return useQuery({
    queryKey: ['config'],
    queryFn: getConfig,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}
