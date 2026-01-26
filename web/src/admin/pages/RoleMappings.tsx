import { useState } from 'react';
import { Plus, Search, Settings, BarChart3, AlertCircle } from 'lucide-react';
import { toast } from 'sonner';
import PageHeader from '../components/shared/PageHeader';
import EmptyState from '../components/shared/EmptyState';
import LoadingState from '../components/shared/LoadingState';
import RoleMappingCard from '../components/config/RoleMappingCard';
import RoleMappingForm from '../components/config/RoleMappingForm';
import StatisticsRoleMappingCard from '../components/config/StatisticsRoleMappingCard';
import StatisticsRoleMappingForm from '../components/config/StatisticsRoleMappingForm';
import DiscordRolesTab from '../components/config/DiscordRolesTab';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import {
  useRoleMappings,
  useCreateRoleMapping,
  useUpdateRoleMapping,
  useDeleteRoleMapping,
} from '../hooks/useRoleMappings';
import {
  useStatisticsRoleMappings,
  useCreateStatisticsRoleMapping,
  useUpdateStatisticsRoleMapping,
  useDeleteStatisticsRoleMapping,
} from '../hooks/useStatisticsRoleMappings';
import { useDiscordRoleAliases } from '../hooks/useDiscordRoles';
import type { RoleMapping, StatisticsRoleMapping, ComparisonOperator } from '@/lib/adminApi';

export default function RoleMappings() {
  // Entitlement mappings state
  const [entitlementSearch, setEntitlementSearch] = useState('');
  const [entitlementFormOpen, setEntitlementFormOpen] = useState(false);
  const [editingEntitlementMapping, setEditingEntitlementMapping] = useState<RoleMapping | undefined>();
  const [deletingEntitlementMapping, setDeletingEntitlementMapping] = useState<RoleMapping | undefined>();

  // Statistics mappings state
  const [statsSearch, setStatsSearch] = useState('');
  const [statsFormOpen, setStatsFormOpen] = useState(false);
  const [editingStatsMapping, setEditingStatsMapping] = useState<StatisticsRoleMapping | undefined>();
  const [deletingStatsMapping, setDeletingStatsMapping] = useState<StatisticsRoleMapping | undefined>();

  // Entitlement queries and mutations
  const { data: mappingsData, isLoading: entitlementLoading, error: entitlementError } = useRoleMappings();
  const createEntitlementMutation = useCreateRoleMapping();
  const updateEntitlementMutation = useUpdateRoleMapping();
  const deleteEntitlementMutation = useDeleteRoleMapping();

  // Statistics queries and mutations
  const { data: statsMappingsData, isLoading: statsLoading, error: statsError } = useStatisticsRoleMappings();
  const createStatsMutation = useCreateStatisticsRoleMapping();
  const updateStatsMutation = useUpdateStatisticsRoleMapping();
  const deleteStatsMutation = useDeleteStatisticsRoleMapping();

  // Shared data
  const { data: aliasesData } = useDiscordRoleAliases();
  const discordRoleAliases = aliasesData?.roles || {};

  // Entitlement data
  const mappings = mappingsData?.mappings || [];
  const filteredMappings = mappings.filter((m) =>
    m.entitlementSku.toLowerCase().includes(entitlementSearch.toLowerCase())
  );

  // Statistics data
  const statsMappings = statsMappingsData?.mappings || [];
  const filteredStatsMappings = statsMappings.filter((m) =>
    m.statCode.toLowerCase().includes(statsSearch.toLowerCase())
  );

  // Entitlement handlers
  const handleCreateEntitlement = () => {
    setEditingEntitlementMapping(undefined);
    setEntitlementFormOpen(true);
  };

  const handleEditEntitlement = (mapping: RoleMapping) => {
    setEditingEntitlementMapping(mapping);
    setEntitlementFormOpen(true);
  };

  const handleEntitlementFormSubmit = async (data: {
    entitlementSku: string;
    discordRoles: string[];
    enabled: boolean;
  }) => {
    try {
      if (editingEntitlementMapping) {
        await updateEntitlementMutation.mutateAsync({
          sku: editingEntitlementMapping.entitlementSku,
          data: {
            discordRoles: data.discordRoles,
            enabled: data.enabled,
          },
        });
        toast.success('Role mapping updated');
      } else {
        await createEntitlementMutation.mutateAsync(data);
        toast.success('Role mapping created');
      }
      setEntitlementFormOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'An error occurred');
    }
  };

  const handleEntitlementToggle = async (mapping: RoleMapping, enabled: boolean) => {
    try {
      await updateEntitlementMutation.mutateAsync({
        sku: mapping.entitlementSku,
        data: { enabled },
      });
      toast.success(enabled ? 'Mapping enabled' : 'Mapping disabled');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to toggle mapping');
    }
  };

  const handleDeleteEntitlement = async () => {
    if (!deletingEntitlementMapping) return;
    try {
      await deleteEntitlementMutation.mutateAsync(deletingEntitlementMapping.entitlementSku);
      toast.success('Role mapping deleted');
      setDeletingEntitlementMapping(undefined);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to delete mapping');
    }
  };

  // Statistics handlers
  const handleCreateStats = () => {
    setEditingStatsMapping(undefined);
    setStatsFormOpen(true);
  };

  const handleEditStats = (mapping: StatisticsRoleMapping) => {
    setEditingStatsMapping(mapping);
    setStatsFormOpen(true);
  };

  const handleStatsFormSubmit = async (data: {
    statCode: string;
    operator: ComparisonOperator;
    threshold: number;
    discordRoles: string[];
    enabled: boolean;
  }) => {
    try {
      if (editingStatsMapping) {
        await updateStatsMutation.mutateAsync({
          id: editingStatsMapping.id,
          data: {
            statCode: data.statCode,
            operator: data.operator,
            threshold: data.threshold,
            discordRoles: data.discordRoles,
            enabled: data.enabled,
          },
        });
        toast.success('Statistics role mapping updated');
      } else {
        await createStatsMutation.mutateAsync(data);
        toast.success('Statistics role mapping created');
      }
      setStatsFormOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'An error occurred');
    }
  };

  const handleStatsToggle = async (mapping: StatisticsRoleMapping, enabled: boolean) => {
    try {
      await updateStatsMutation.mutateAsync({
        id: mapping.id,
        data: { enabled },
      });
      toast.success(enabled ? 'Mapping enabled' : 'Mapping disabled');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to toggle mapping');
    }
  };

  const handleDeleteStats = async () => {
    if (!deletingStatsMapping) return;
    try {
      await deleteStatsMutation.mutateAsync(deletingStatsMapping.id);
      toast.success('Statistics role mapping deleted');
      setDeletingStatsMapping(undefined);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to delete mapping');
    }
  };

  return (
    <div>
      <PageHeader
        title="Role Mappings"
        description="Map AccelByte entitlements and statistics to Discord roles"
      />

      <Tabs defaultValue="entitlements" className="space-y-6">
        <TabsList>
          <TabsTrigger value="entitlements">Entitlements</TabsTrigger>
          <TabsTrigger value="statistics">Statistics</TabsTrigger>
          <TabsTrigger value="discord-roles">Discord Roles</TabsTrigger>
        </TabsList>

        {/* Entitlements Tab */}
        <TabsContent value="entitlements" className="space-y-6">
          {entitlementLoading ? (
            <LoadingState message="Loading role mappings..." />
          ) : entitlementError ? (
            <Alert variant="destructive">
              <AlertCircle className="h-4 w-4" />
              <AlertDescription>
                Failed to load role mappings. Please try refreshing the page.
              </AlertDescription>
            </Alert>
          ) : (
            <>
              <Alert>
                <AlertDescription>
                  Map AccelByte entitlement SKUs to Discord roles. Users with matching entitlements
                  will receive the configured roles on sync.
                </AlertDescription>
              </Alert>

              <div className="flex items-center justify-between">
                {mappings.length > 0 && (
                  <div className="relative max-w-sm">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                    <Input
                      placeholder="Search by entitlement SKU..."
                      className="pl-9"
                      value={entitlementSearch}
                      onChange={(e) => setEntitlementSearch(e.target.value)}
                    />
                  </div>
                )}
                <Button onClick={handleCreateEntitlement} className={mappings.length === 0 ? 'ml-auto' : ''}>
                  <Plus className="h-4 w-4 mr-2" />
                  Add Mapping
                </Button>
              </div>

              {mappings.length === 0 ? (
                <EmptyState
                  icon={Settings}
                  title="No entitlement role mappings configured"
                  description="Create your first role mapping to start syncing Discord roles based on AccelByte entitlements."
                />
              ) : filteredMappings.length === 0 ? (
                <EmptyState
                  title="No matching mappings"
                  description={`No role mappings found matching "${entitlementSearch}"`}
                />
              ) : (
                <div className="grid gap-4 md:grid-cols-2">
                  {filteredMappings.map((mapping) => (
                    <RoleMappingCard
                      key={mapping.entitlementSku}
                      mapping={mapping}
                      discordRoleAliases={discordRoleAliases}
                      onEdit={() => handleEditEntitlement(mapping)}
                      onDelete={() => setDeletingEntitlementMapping(mapping)}
                      onToggle={(enabled) => handleEntitlementToggle(mapping, enabled)}
                      isToggling={updateEntitlementMutation.isPending}
                    />
                  ))}
                </div>
              )}
            </>
          )}
        </TabsContent>

        {/* Statistics Tab */}
        <TabsContent value="statistics" className="space-y-6">
          {statsLoading ? (
            <LoadingState message="Loading statistics role mappings..." />
          ) : statsError ? (
            <Alert variant="destructive">
              <AlertCircle className="h-4 w-4" />
              <AlertDescription>
                Failed to load statistics role mappings. Please try refreshing the page.
              </AlertDescription>
            </Alert>
          ) : (
            <>
              <Alert>
                <AlertDescription>
                  Map player statistics (MMR, wins, playtime) to Discord roles based on threshold
                  conditions. Multiple mappings for the same stat are evaluated independently.
                </AlertDescription>
              </Alert>

              <div className="flex items-center justify-between">
                {statsMappings.length > 0 && (
                  <div className="relative max-w-sm">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                    <Input
                      placeholder="Search by stat code..."
                      className="pl-9"
                      value={statsSearch}
                      onChange={(e) => setStatsSearch(e.target.value)}
                    />
                  </div>
                )}
                <Button onClick={handleCreateStats} className={statsMappings.length === 0 ? 'ml-auto' : ''}>
                  <Plus className="h-4 w-4 mr-2" />
                  Add Mapping
                </Button>
              </div>

              {statsMappings.length === 0 ? (
                <EmptyState
                  icon={BarChart3}
                  title="No statistics role mappings configured"
                  description="Create your first mapping to sync Discord roles based on player statistics like MMR, wins, or playtime."
                />
              ) : filteredStatsMappings.length === 0 ? (
                <EmptyState
                  title="No matching mappings"
                  description={`No statistics role mappings found matching "${statsSearch}"`}
                />
              ) : (
                <div className="grid gap-4 md:grid-cols-2">
                  {filteredStatsMappings.map((mapping) => (
                    <StatisticsRoleMappingCard
                      key={mapping.id}
                      mapping={mapping}
                      discordRoleAliases={discordRoleAliases}
                      onEdit={() => handleEditStats(mapping)}
                      onDelete={() => setDeletingStatsMapping(mapping)}
                      onToggle={(enabled) => handleStatsToggle(mapping, enabled)}
                      isToggling={updateStatsMutation.isPending}
                    />
                  ))}
                </div>
              )}
            </>
          )}
        </TabsContent>

        {/* Discord Roles Tab */}
        <TabsContent value="discord-roles">
          <DiscordRolesTab />
        </TabsContent>
      </Tabs>

      {/* Entitlement Form Dialog */}
      <RoleMappingForm
        open={entitlementFormOpen}
        onOpenChange={setEntitlementFormOpen}
        mapping={editingEntitlementMapping}
        onSubmit={handleEntitlementFormSubmit}
        isSubmitting={createEntitlementMutation.isPending || updateEntitlementMutation.isPending}
      />

      {/* Statistics Form Dialog */}
      <StatisticsRoleMappingForm
        open={statsFormOpen}
        onOpenChange={setStatsFormOpen}
        mapping={editingStatsMapping}
        onSubmit={handleStatsFormSubmit}
        isSubmitting={createStatsMutation.isPending || updateStatsMutation.isPending}
      />

      {/* Entitlement Delete Dialog */}
      <AlertDialog open={!!deletingEntitlementMapping} onOpenChange={() => setDeletingEntitlementMapping(undefined)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete Role Mapping?</AlertDialogTitle>
            <AlertDialogDescription>
              Are you sure you want to delete the mapping for "{deletingEntitlementMapping?.entitlementSku}"?
              This action cannot be undone. Users with this entitlement will lose their associated
              Discord roles on the next sync.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteEntitlement}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              {deleteEntitlementMutation.isPending ? 'Deleting...' : 'Delete'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Statistics Delete Dialog */}
      <AlertDialog open={!!deletingStatsMapping} onOpenChange={() => setDeletingStatsMapping(undefined)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete Statistics Role Mapping?</AlertDialogTitle>
            <AlertDialogDescription>
              Are you sure you want to delete the mapping for "{deletingStatsMapping?.statCode}"?
              This action cannot be undone. Users who meet this condition will lose their associated
              Discord roles on the next sync.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteStats}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              {deleteStatsMutation.isPending ? 'Deleting...' : 'Delete'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
