import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getDiscordRoles, getDiscordRoleAliases, updateDiscordRoleAliases } from '@/lib/adminApi';

export function useDiscordRoles() {
  return useQuery({
    queryKey: ['discordRoles'],
    queryFn: getDiscordRoles,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

export function useDiscordRoleAliases() {
  return useQuery({
    queryKey: ['discordRoleAliases'],
    queryFn: getDiscordRoleAliases,
    staleTime: 60 * 1000, // 1 minute
  });
}

export function useUpdateDiscordRoleAliases() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (roles: Record<string, string>) => updateDiscordRoleAliases(roles),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['discordRoleAliases'] });
    },
  });
}
