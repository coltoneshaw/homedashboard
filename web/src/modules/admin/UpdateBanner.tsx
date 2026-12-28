import { Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { updateNow, useUpdateFailure, useUpdateStatus, useVersions } from '@/lib/newVersion';
import { Button, Panel, Text } from '@/shared/ds';

/**
One slim line across the very top of Admin, over the menu and the bar,
while the server runs a newer version than this page: which two versions,
and Update. "Updating" while the new version comes down; "Update failed"
with why, that this page keeps working, and Try again if its tries did not
bring it whole. Up to date, nothing.
*/
export function UpdateBanner() {
  const { page, server } = useVersions();
  const status = useUpdateStatus();
  const why = useUpdateFailure();
  if (page === undefined || server === undefined || page === server) return null;
  if (status === 'failed') {
    return (
      <Band
        kind="urgent"
        label="Update failed"
        action={
          <Button kind="soft" size="sm" onClick={updateNow}>
            Try again
          </Button>
        }
      >
        {why === undefined ? null : <Text size="sm">{why}</Text>}
        <Text size="sm">Still working on {page}.</Text>
      </Band>
    );
  }
  const isGetting = status === 'getting';
  return (
    <Band
      kind="accent"
      label={isGetting ? 'Updating' : 'Update ready'}
      action={
        <Button kind="primary" size="sm" onClick={updateNow} loading={isGetting}>
          {isGetting ? 'Getting the update' : 'Update'}
        </Button>
      }
    >
      <Text size="sm">
        Server {server}, this page {page}
      </Text>
    </Band>
  );
}

function Band({
  kind,
  label,
  action,
  children,
}: {
  kind: 'accent' | 'urgent';
  label: string;
  action: ReactNode;
  children: ReactNode;
}) {
  return (
    <Panel kind={kind} radius={0} px="md" py="xs" role={kind === 'urgent' ? 'alert' : 'status'}>
      <Group justify="space-between" align="center" gap="sm">
        <Group gap="sm" align="baseline">
          <Text size="sm" kind="strong">
            {label}
          </Text>
          {children}
        </Group>
        {action}
      </Group>
    </Panel>
  );
}
