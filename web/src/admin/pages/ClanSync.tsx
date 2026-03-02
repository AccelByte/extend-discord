import { useState } from 'react';
import { AlertCircle, Check, X, Ban, Save, Users, RefreshCw } from 'lucide-react';
import PageHeader from '../components/shared/PageHeader';
import LoadingState from '../components/shared/LoadingState';
import {
  useClanSync,
  useApproveClanSync,
  useRejectClanSync,
  useRevokeClanSync,
  useUpdateClanSyncMax,
} from '../hooks/useClanSync';
import type { ClanSyncRequestInfo } from '@/lib/adminApi';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

function formatDate(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleString();
  } catch {
    return dateStr;
  }
}

function ProgressBar({ value, max, className }: { value: number; max: number; className?: string }) {
  const pct = max > 0 ? Math.min((value / max) * 100, 100) : 0;
  return (
    <div className={`h-2 w-full rounded-full bg-muted ${className || ''}`}>
      <div
        className="h-full rounded-full bg-primary transition-all"
        style={{ width: `${pct}%` }}
      />
    </div>
  );
}

function StatusBadge({ status }: { status: ClanSyncRequestInfo['status'] }) {
  const variants: Record<string, 'default' | 'secondary' | 'destructive' | 'outline'> = {
    pending: 'outline',
    approved: 'default',
    rejected: 'destructive',
    revoked: 'secondary',
  };
  return <Badge variant={variants[status] || 'outline'}>{status}</Badge>;
}

function RequestCard({
  request,
  onApprove,
  onReject,
  onRevoke,
  budgetRemaining,
  isApprovePending,
  isRevokePending,
}: {
  request: ClanSyncRequestInfo;
  onApprove: (groupId: string) => void;
  onReject: (groupId: string) => void;
  onRevoke: (groupId: string) => void;
  budgetRemaining: number;
  isApprovePending: boolean;
  isRevokePending: boolean;
}) {
  return (
    <Card>
      <CardContent className="p-4">
        <div className="flex items-start justify-between gap-4">
          <div className="flex-1 space-y-1">
            <div className="flex items-center gap-2">
              <span className="font-semibold">{request.groupName}</span>
              <StatusBadge status={request.status} />
            </div>
            <p className="text-xs text-muted-foreground font-mono">{request.abGroupId}</p>
            <p className="text-sm text-muted-foreground">
              Requester: <span className="font-mono">{request.requesterDiscordId}</span>
            </p>
            <p className="text-xs text-muted-foreground">
              Requested: {formatDate(request.requestedAt)}
            </p>

            {request.clanInfo === null && (
              <p className="text-xs text-muted-foreground italic">Clan no longer exists</p>
            )}

            {request.clanInfo && (
              <div className="mt-2 space-y-1">
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <Users className="h-3 w-3" />
                  <span>
                    {request.clanInfo.memberCount} / {request.clanInfo.maxMembers} members
                  </span>
                  <span className="text-muted-foreground/50">|</span>
                  <span>Join: {request.clanInfo.joinType}</span>
                  <span className="text-muted-foreground/50">|</span>
                  <span>{request.clanInfo.leaderCount} leader(s)</span>
                </div>
                <ProgressBar
                  value={request.clanInfo.memberCount}
                  max={request.clanInfo.maxMembers}
                  className="max-w-48"
                />
              </div>
            )}

            {request.status === 'rejected' && request.rejectReason && (
              <p className="text-xs text-destructive mt-1">
                Reason: {request.rejectReason}
              </p>
            )}

            {request.decidedAt && (
              <p className="text-xs text-muted-foreground">
                Decided: {formatDate(request.decidedAt)}
                {request.decidedBy ? ` by ${request.decidedBy}` : ''}
              </p>
            )}

            {request.discordRoleId && (
              <p className="text-xs text-muted-foreground">
                Discord Role: <span className="font-mono">{request.discordRoleId}</span>
              </p>
            )}
          </div>

          <div className="flex items-center gap-2 shrink-0">
            {request.status === 'pending' && (
              <>
                <Button
                  size="sm"
                  variant="default"
                  onClick={() => onApprove(request.abGroupId)}
                  disabled={budgetRemaining <= 0 || isApprovePending}
                  title={budgetRemaining <= 0 ? 'No budget remaining' : 'Approve sync'}
                >
                  <Check className="h-4 w-4 mr-1" />
                  Approve
                </Button>
                <Button
                  size="sm"
                  variant="destructive"
                  onClick={() => onReject(request.abGroupId)}
                >
                  <X className="h-4 w-4 mr-1" />
                  Reject
                </Button>
              </>
            )}
            {request.status === 'approved' && (
              <Button
                size="sm"
                variant="outline"
                className="text-orange-600 border-orange-300 hover:bg-orange-50"
                onClick={() => onRevoke(request.abGroupId)}
                disabled={isRevokePending}
              >
                <Ban className="h-4 w-4 mr-1" />
                Revoke
              </Button>
            )}
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

export default function ClanSync() {
  const { data, isLoading, error, refetch, isFetching } = useClanSync();
  const approveMutation = useApproveClanSync();
  const rejectMutation = useRejectClanSync();
  const revokeMutation = useRevokeClanSync();
  const updateMaxMutation = useUpdateClanSyncMax();

  const [maxInput, setMaxInput] = useState<string>('');
  const [maxEditing, setMaxEditing] = useState(false);

  const [rejectDialogOpen, setRejectDialogOpen] = useState(false);
  const [rejectGroupId, setRejectGroupId] = useState<string>('');
  const [rejectReason, setRejectReason] = useState('');

  const handleOpenRejectDialog = (groupId: string) => {
    setRejectGroupId(groupId);
    setRejectReason('');
    setRejectDialogOpen(true);
  };

  const handleConfirmReject = () => {
    rejectMutation.mutate({ groupId: rejectGroupId, reason: rejectReason || undefined });
    setRejectDialogOpen(false);
  };

  const handleSaveMax = () => {
    const val = parseInt(maxInput, 10);
    if (isNaN(val) || val < 0) return;
    updateMaxMutation.mutate(val);
    setMaxEditing(false);
  };

  if (isLoading) {
    return (
      <div>
        <PageHeader title="Clan Sync" description="Manage clan-to-Discord role sync requests" />
        <LoadingState message="Loading clan sync data..." />
      </div>
    );
  }

  if (error) {
    return (
      <div>
        <PageHeader title="Clan Sync" description="Manage clan-to-Discord role sync requests" />
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>
            Failed to load clan sync data. Please try refreshing the page.
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  if (!data) return null;

  const { requests, summary, maxSyncedClans, budgetRemaining } = data;
  const approvedCount = summary.approved;

  const filterByStatus = (status: ClanSyncRequestInfo['status']) =>
    requests.filter((r) => r.status === status);

  const renderRequestList = (items: ClanSyncRequestInfo[]) => {
    if (items.length === 0) {
      return (
        <p className="text-sm text-muted-foreground py-8 text-center">No requests in this category.</p>
      );
    }
    return (
      <div className="space-y-3">
        {items.map((req) => (
          <RequestCard
            key={req.abGroupId}
            request={req}
            onApprove={(id) => approveMutation.mutate(id)}
            onReject={handleOpenRejectDialog}
            onRevoke={(id) => revokeMutation.mutate(id)}
            budgetRemaining={budgetRemaining}
            isApprovePending={approveMutation.isPending}
            isRevokePending={revokeMutation.isPending}
          />
        ))}
      </div>
    );
  };

  return (
    <div>
      <PageHeader
        title="Clan Sync"
        description="Manage clan-to-Discord role sync requests"
        actions={
          <Button variant="outline" size="sm" onClick={() => refetch()} disabled={isFetching}>
            <RefreshCw className={`h-4 w-4 mr-1 ${isFetching ? 'animate-spin' : ''}`} />
            Refresh
          </Button>
        }
      />

      {/* Budget bar */}
      <Card className="mb-6">
        <CardHeader className="pb-3">
          <CardTitle className="text-base flex items-center gap-2">
            <Users className="h-4 w-4" />
            Sync Budget
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex items-center justify-between text-sm">
            <span>
              {approvedCount} / {maxSyncedClans} synced clans
            </span>
            <span className="text-muted-foreground">
              {budgetRemaining} remaining
            </span>
          </div>
          <ProgressBar value={approvedCount} max={maxSyncedClans} />

          <div className="flex items-center gap-2">
            {maxEditing ? (
              <>
                <Label htmlFor="maxSyncInput" className="text-sm shrink-0">
                  Max synced clans:
                </Label>
                <Input
                  id="maxSyncInput"
                  type="number"
                  min={0}
                  value={maxInput}
                  onChange={(e) => setMaxInput(e.target.value)}
                  className="w-24"
                />
                <Button size="sm" onClick={handleSaveMax} disabled={updateMaxMutation.isPending}>
                  <Save className="h-4 w-4 mr-1" />
                  Save
                </Button>
                <Button size="sm" variant="outline" onClick={() => setMaxEditing(false)}>
                  Cancel
                </Button>
              </>
            ) : (
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  setMaxInput(String(maxSyncedClans));
                  setMaxEditing(true);
                }}
              >
                Edit max
              </Button>
            )}
          </div>
        </CardContent>
      </Card>

      {/* Tabs */}
      <Tabs defaultValue="pending">
        <TabsList>
          <TabsTrigger value="pending">
            Pending ({summary.pending})
          </TabsTrigger>
          <TabsTrigger value="approved">
            Approved ({summary.approved})
          </TabsTrigger>
          <TabsTrigger value="rejected">
            Rejected ({summary.rejected})
          </TabsTrigger>
          <TabsTrigger value="revoked">
            Revoked ({summary.revoked})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="pending">{renderRequestList(filterByStatus('pending'))}</TabsContent>
        <TabsContent value="approved">{renderRequestList(filterByStatus('approved'))}</TabsContent>
        <TabsContent value="rejected">{renderRequestList(filterByStatus('rejected'))}</TabsContent>
        <TabsContent value="revoked">{renderRequestList(filterByStatus('revoked'))}</TabsContent>
      </Tabs>

      {/* Reject dialog */}
      <Dialog open={rejectDialogOpen} onOpenChange={setRejectDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Reject Clan Sync</DialogTitle>
            <DialogDescription>
              Optionally provide a reason for rejecting this sync request.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2">
            <Label htmlFor="rejectReason">Reason (optional)</Label>
            <Input
              id="rejectReason"
              value={rejectReason}
              onChange={(e) => setRejectReason(e.target.value)}
              placeholder="e.g., Clan does not meet requirements"
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRejectDialogOpen(false)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              onClick={handleConfirmReject}
              disabled={rejectMutation.isPending}
            >
              {rejectMutation.isPending ? 'Rejecting...' : 'Reject'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
