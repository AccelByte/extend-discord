import { useState, useEffect } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';
import { X, Loader2, AlertCircle } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useDiscordRoleAliases } from '../../hooks/useDiscordRoles';
import type { RoleMapping } from '@/lib/adminApi';

interface RoleMappingFormProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  mapping?: RoleMapping;
  onSubmit: (data: { entitlementSku: string; discordRoles: string[]; enabled: boolean }) => void;
  isSubmitting?: boolean;
}

export default function RoleMappingForm({
  open,
  onOpenChange,
  mapping,
  onSubmit,
  isSubmitting,
}: RoleMappingFormProps) {
  const [entitlementSku, setEntitlementSku] = useState('');
  const [selectedRoleNames, setSelectedRoleNames] = useState<string[]>([]);
  const [enabled, setEnabled] = useState(true);

  const { data: aliasesData, isLoading: rolesLoading } = useDiscordRoleAliases();

  // Convert aliases map to array for display: { name: roleId } -> [{ name, roleId }]
  const discordRoles = aliasesData?.roles
    ? Object.entries(aliasesData.roles).map(([name, roleId]) => ({ name, roleId }))
    : [];

  // Reset form when dialog opens/closes or mapping changes
  useEffect(() => {
    if (open) {
      if (mapping) {
        setEntitlementSku(mapping.entitlementSku);
        // Convert roleIds back to names for internal tracking
        const names = mapping.discordRoles.map((roleId) => {
          const role = discordRoles.find((r) => r.roleId === roleId);
          return role?.name || roleId;
        });
        setSelectedRoleNames(names);
        setEnabled(mapping.enabled);
      } else {
        setEntitlementSku('');
        setSelectedRoleNames([]);
        setEnabled(true);
      }
    }
  }, [open, mapping, discordRoles.length]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    // Convert names to roleIds for submission
    const roleIds = selectedRoleNames.map((name) => {
      const role = discordRoles.find((r) => r.name === name);
      return role?.roleId || name;
    });
    onSubmit({
      entitlementSku,
      discordRoles: roleIds,
      enabled,
    });
  };

  const toggleRole = (name: string) => {
    setSelectedRoleNames((prev) =>
      prev.includes(name) ? prev.filter((n) => n !== name) : [...prev, name]
    );
  };

  const isEditing = !!mapping;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>{isEditing ? 'Edit Role Mapping' : 'Add Role Mapping'}</DialogTitle>
            <DialogDescription>
              {isEditing
                ? 'Modify the Discord roles for this entitlement.'
                : 'Map an AccelByte entitlement SKU to one or more Discord roles.'}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="sku">Entitlement SKU *</Label>
              <Input
                id="sku"
                value={entitlementSku}
                onChange={(e) => setEntitlementSku(e.target.value)}
                placeholder="e.g., PREMIUM_TIER_1"
                disabled={isEditing}
                required
              />
              <p className="text-xs text-muted-foreground">
                The AccelByte entitlement SKU to match
              </p>
            </div>

            <div className="space-y-2">
              <Label>Discord Roles *</Label>
              {rolesLoading ? (
                <div className="flex items-center gap-2 text-sm text-muted-foreground py-2">
                  <Loader2 className="h-4 w-4 animate-spin" />
                  Loading roles...
                </div>
              ) : discordRoles.length === 0 ? (
                <Alert>
                  <AlertCircle className="h-4 w-4" />
                  <AlertDescription>
                    No Discord roles configured. Go to the "Discord Roles" tab to add roles first.
                  </AlertDescription>
                </Alert>
              ) : (
                <>
                  {/* Selected roles */}
                  {selectedRoleNames.length > 0 && (
                    <div className="flex flex-wrap gap-2 mb-2">
                      {selectedRoleNames.map((name) => (
                        <Badge
                          key={name}
                          variant="secondary"
                          className="flex items-center gap-1"
                        >
                          {name}
                          <button
                            type="button"
                            onClick={() => toggleRole(name)}
                            className="ml-1 hover:bg-muted rounded"
                          >
                            <X className="h-3 w-3" />
                          </button>
                        </Badge>
                      ))}
                    </div>
                  )}

                  {/* Role selection */}
                  <div className="border rounded-md max-h-48 overflow-y-auto">
                    {discordRoles.map((role) => (
                      <button
                        key={role.name}
                        type="button"
                        onClick={() => toggleRole(role.name)}
                        className={`w-full flex items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-accent transition-colors ${
                          selectedRoleNames.includes(role.name) ? 'bg-accent' : ''
                        }`}
                      >
                        <span className="truncate">{role.name}</span>
                        <span className="text-xs text-muted-foreground font-mono">{role.roleId}</span>
                      </button>
                    ))}
                  </div>
                </>
              )}
              <p className="text-xs text-muted-foreground">
                Select one or more Discord roles to assign
              </p>
            </div>

            <div className="flex items-center gap-3">
              <Switch id="enabled" checked={enabled} onCheckedChange={setEnabled} />
              <div className="space-y-0.5">
                <Label htmlFor="enabled">Enabled</Label>
                <p className="text-xs text-muted-foreground">
                  Disabled mappings won't sync roles
                </p>
              </div>
            </div>
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button
              type="submit"
              disabled={!entitlementSku || selectedRoleNames.length === 0 || isSubmitting}
            >
              {isSubmitting ? (
                <>
                  <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  Saving...
                </>
              ) : isEditing ? (
                'Save Changes'
              ) : (
                'Create Mapping'
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
