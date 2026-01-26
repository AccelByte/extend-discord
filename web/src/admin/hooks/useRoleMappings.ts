import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  getRoleMappings,
  createRoleMapping,
  updateRoleMapping,
  deleteRoleMapping,
  type CreateRoleMappingRequest,
  type UpdateRoleMappingRequest,
} from '@/lib/adminApi';

export function useRoleMappings() {
  return useQuery({
    queryKey: ['roleMappings'],
    queryFn: getRoleMappings,
    staleTime: 60 * 1000, // 1 minute
  });
}

export function useCreateRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateRoleMappingRequest) => createRoleMapping(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['roleMappings'] });
    },
  });
}

export function useUpdateRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ sku, data }: { sku: string; data: UpdateRoleMappingRequest }) =>
      updateRoleMapping(sku, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['roleMappings'] });
    },
  });
}

export function useDeleteRoleMapping() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (sku: string) => deleteRoleMapping(sku),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['roleMappings'] });
    },
  });
}
