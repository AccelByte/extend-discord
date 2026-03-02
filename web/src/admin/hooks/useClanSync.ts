import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getClanSync, approveClanSync, rejectClanSync, revokeClanSync, updateClanSyncMax } from '@/lib/adminApi';
import { toast } from 'sonner';

export function useClanSync() {
  return useQuery({
    queryKey: ['clan-sync'],
    queryFn: getClanSync,
  });
}

export function useApproveClanSync() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (groupId: string) => approveClanSync(groupId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['clan-sync'] });
      toast.success('Clan sync approved');
    },
    onError: (error: Error) => {
      toast.error(error.message);
    },
  });
}

export function useRejectClanSync() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ groupId, reason }: { groupId: string; reason?: string }) =>
      rejectClanSync(groupId, reason),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['clan-sync'] });
      toast.success('Clan sync rejected');
    },
    onError: (error: Error) => {
      toast.error(error.message);
    },
  });
}

export function useRevokeClanSync() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (groupId: string) => revokeClanSync(groupId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['clan-sync'] });
      toast.success('Clan sync revoked');
    },
    onError: (error: Error) => {
      toast.error(error.message);
    },
  });
}

export function useUpdateClanSyncMax() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (max: number) => updateClanSyncMax(max),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['clan-sync'] });
      toast.success('Max synced clans updated');
    },
    onError: (error: Error) => {
      toast.error(error.message);
    },
  });
}
