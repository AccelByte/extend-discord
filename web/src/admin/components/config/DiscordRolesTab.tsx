import { useState } from 'react';
import { Plus, Trash2, Save, AlertCircle } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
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
import LoadingState from '../shared/LoadingState';
import EmptyState from '../shared/EmptyState';
import { useDiscordRoleAliases, useUpdateDiscordRoleAliases, useDiscordRoles } from '../../hooks/useDiscordRoles';

interface RoleEntry {
  name: string;
  roleId: string;
}

function intToHex(color: number): string {
  if (color === 0) return '#99aab5';
  return '#' + color.toString(16).padStart(6, '0');
}

export default function DiscordRolesTab() {
  const { data: aliasesData, isLoading, error } = useDiscordRoleAliases();
  const { data: discordRolesData } = useDiscordRoles();
  const updateMutation = useUpdateDiscordRoleAliases();

  const [entries, setEntries] = useState<RoleEntry[]>([]);
  const [hasChanges, setHasChanges] = useState(false);
  const [deletingEntry, setDeletingEntry] = useState<RoleEntry | null>(null);

  const discordRoles = discordRolesData?.roles || [];

  // Initialize entries from data
  useState(() => {
    if (aliasesData?.roles) {
      const initialEntries = Object.entries(aliasesData.roles).map(([name, roleId]) => ({
        name,
        roleId,
      }));
      setEntries(initialEntries);
    }
  });

  // Sync entries when data loads
  if (aliasesData?.roles && entries.length === 0 && Object.keys(aliasesData.roles).length > 0) {
    const initialEntries = Object.entries(aliasesData.roles).map(([name, roleId]) => ({
      name,
      roleId,
    }));
    setEntries(initialEntries);
  }

  const getRoleInfo = (roleId: string) => {
    return discordRoles.find((r) => r.id === roleId);
  };

  const addEntry = () => {
    setEntries([...entries, { name: '', roleId: '' }]);
    setHasChanges(true);
  };

  const updateEntry = (index: number, field: 'name' | 'roleId', value: string) => {
    const updated = [...entries];
    updated[index] = { ...updated[index], [field]: value };
    setEntries(updated);
    setHasChanges(true);
  };

  const confirmDelete = (entry: RoleEntry) => {
    setDeletingEntry(entry);
  };

  const deleteEntry = () => {
    if (!deletingEntry) return;
    setEntries(entries.filter((e) => e.name !== deletingEntry.name || e.roleId !== deletingEntry.roleId));
    setHasChanges(true);
    setDeletingEntry(null);
  };

  const handleSave = async () => {
    // Validate entries
    const validEntries = entries.filter((e) => e.name.trim() && e.roleId.trim());
    const duplicateNames = validEntries.filter(
      (e, i) => validEntries.findIndex((x) => x.name === e.name) !== i
    );

    if (duplicateNames.length > 0) {
      toast.error('Duplicate role names are not allowed');
      return;
    }

    // Convert to map
    const rolesMap: Record<string, string> = {};
    for (const entry of validEntries) {
      rolesMap[entry.name.trim()] = entry.roleId.trim();
    }

    try {
      await updateMutation.mutateAsync(rolesMap);
      setEntries(validEntries);
      setHasChanges(false);
      toast.success('Discord roles saved');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to save');
    }
  };

  if (isLoading) {
    return <LoadingState message="Loading Discord roles..." />;
  }

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertCircle className="h-4 w-4" />
        <AlertDescription>
          Failed to load Discord roles. Please try refreshing the page.
        </AlertDescription>
      </Alert>
    );
  }

  return (
    <div className="space-y-6">
      <Alert>
        <AlertDescription>
          Define friendly names for Discord role IDs. These names can be used for easier reference.
        </AlertDescription>
      </Alert>

      {entries.length === 0 ? (
        <Card>
          <CardContent className="pt-6">
            <EmptyState
              title="No Discord roles configured"
              description="Add Discord roles with friendly names to make management easier."
              action={
                <Button onClick={addEntry}>
                  <Plus className="h-4 w-4 mr-2" />
                  Add Role
                </Button>
              }
            />
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardHeader>
            <CardTitle>Discord Roles</CardTitle>
            <CardDescription>
              Map friendly names to Discord role IDs
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {entries.map((entry, index) => {
              const roleInfo = getRoleInfo(entry.roleId);
              return (
                <div key={index} className="flex items-end gap-4">
                  <div className="flex-1 space-y-2">
                    <Label htmlFor={`name-${index}`}>Role Name</Label>
                    <Input
                      id={`name-${index}`}
                      value={entry.name}
                      onChange={(e) => updateEntry(index, 'name', e.target.value)}
                      placeholder="e.g., Premium"
                    />
                  </div>
                  <div className="flex-1 space-y-2">
                    <Label htmlFor={`roleId-${index}`}>Discord Role ID</Label>
                    <div className="flex items-center gap-2">
                      <Input
                        id={`roleId-${index}`}
                        value={entry.roleId}
                        onChange={(e) => updateEntry(index, 'roleId', e.target.value)}
                        placeholder="e.g., 123456789012345678"
                        className="font-mono"
                      />
                      {roleInfo && (
                        <div
                          className="w-4 h-4 rounded-full flex-shrink-0"
                          style={{ backgroundColor: intToHex(roleInfo.color) }}
                          title={roleInfo.name}
                        />
                      )}
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => confirmDelete(entry)}
                    className="flex-shrink-0"
                  >
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                </div>
              );
            })}

            <div className="flex items-center justify-between pt-4 border-t">
              <Button variant="outline" onClick={addEntry}>
                <Plus className="h-4 w-4 mr-2" />
                Add Role
              </Button>

              <Button onClick={handleSave} disabled={!hasChanges || updateMutation.isPending}>
                <Save className="h-4 w-4 mr-2" />
                {updateMutation.isPending ? 'Saving...' : 'Save Changes'}
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      <AlertDialog open={!!deletingEntry} onOpenChange={() => setDeletingEntry(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete Role?</AlertDialogTitle>
            <AlertDialogDescription>
              Are you sure you want to delete "{deletingEntry?.name}"?
              This will remove the role alias. You'll need to save changes to apply.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={deleteEntry}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
