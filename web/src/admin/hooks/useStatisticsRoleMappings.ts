import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  getStatisticsRoleMappings,
  createStatisticsRoleMapping,
  updateStatisticsRoleMapping,
  deleteStatisticsRoleMapping,
  type CreateStatisticsRoleMappingRequest,
  type UpdateStatisticsRoleMappingRequest,
} from '@/lib/adminApi';

export function useStatisticsRoleMappings() {
  return useQuery({
    queryKey: ['statisticsRoleMappings'],
    queryFn: getStatisticsRoleMappings,
    staleTime: 60 * 1000, // 1 minute
  });
}

export function useCreateStatisticsRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateStatisticsRoleMappingRequest) =>
      createStatisticsRoleMapping(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['statisticsRoleMappings'] });
    },
  });
}

export function useUpdateStatisticsRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateStatisticsRoleMappingRequest }) =>
      updateStatisticsRoleMapping(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['statisticsRoleMappings'] });
    },
  });
}

export function useDeleteStatisticsRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteStatisticsRoleMapping(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['statisticsRoleMappings'] });
    },
  });
}
