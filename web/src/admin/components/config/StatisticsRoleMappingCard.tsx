import { Pencil, Trash2 } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import type { StatisticsRoleMapping, ComparisonOperator } from '@/lib/adminApi';

interface StatisticsRoleMappingCardProps {
  mapping: StatisticsRoleMapping;
  discordRoleAliases: Record<string, string>; // name -> roleId
  onEdit: () => void;
  onDelete: () => void;
  onToggle: (enabled: boolean) => void;
  isToggling?: boolean;
}

const operatorSymbols: Record<ComparisonOperator, string> = {
  gte: '>=',
  gt: '>',
  lte: '<=',
  lt: '<',
  eq: '=',
};

export default function StatisticsRoleMappingCard({
  mapping,
  discordRoleAliases,
  onEdit,
  onDelete,
  onToggle,
  isToggling,
}: StatisticsRoleMappingCardProps) {
  // Create reverse lookup: roleId -> name
  const roleIdToName: Record<string, string> = {};
  for (const [name, roleId] of Object.entries(discordRoleAliases)) {
    roleIdToName[roleId] = name;
  }

  const getRoleName = (roleId: string): string => {
    return roleIdToName[roleId] || roleId;
  };

  const operatorSymbol = operatorSymbols[mapping.operator] || mapping.operator;

  return (
    <Card className={!mapping.enabled ? 'opacity-60' : ''}>
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <Switch
              checked={mapping.enabled}
              onCheckedChange={onToggle}
              disabled={isToggling}
              aria-label={mapping.enabled ? 'Disable mapping' : 'Enable mapping'}
            />
            <div>
              <CardTitle className="text-base">
                <span className="font-mono">{mapping.statCode}</span>
                <span className="mx-2 text-muted-foreground">{operatorSymbol}</span>
                <span className="font-mono">{mapping.threshold}</span>
              </CardTitle>
              {!mapping.enabled && (
                <span className="text-xs text-muted-foreground">Disabled</span>
              )}
            </div>
          </div>
          <div className="flex gap-1">
            <Button variant="ghost" size="icon" onClick={onEdit}>
              <Pencil className="h-4 w-4" />
              <span className="sr-only">Edit</span>
            </Button>
            <Button variant="ghost" size="icon" onClick={onDelete}>
              <Trash2 className="h-4 w-4 text-destructive" />
              <span className="sr-only">Delete</span>
            </Button>
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <div className="flex flex-wrap gap-2">
          {mapping.discordRoles.map((roleId) => (
            <Badge key={roleId} variant="outline" className="flex items-center gap-1.5">
              {getRoleName(roleId)}
            </Badge>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
