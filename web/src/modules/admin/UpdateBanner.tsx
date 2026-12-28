import { Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { updateNow, useUpdateFailure, useUpdateStatus, useVersions } from '@/lib/newVersion';
import { Button, Callout, Text } from '@/shared/ds';

/**
A band across the very top of Admin, over the menu and the bar, while the
server runs a newer version than this page: which two versions, and Update.
"Updating" while the new version comes down; "Update failed" with why, that
this page keeps working, and Try again if its tries did not bring it whole.
Up to date, nothing.
*/
export function UpdateBanner() {
  const { page, server } = useVersions();
  const status = useUpdateStatus();
  const why = useUpdateFailure();
  if (page === undefined || server === undefined || page === server) return null;
  if (status === 'failed') {
    return (
      <Callout kind="error" title="Update failed">
        <Line
          action={
            <Button kind="soft" size="sm" onClick={updateNow}>
              Try again
            </Button>
          }
        >
          {why === undefined ? null : <Text size="sm">{why}</Text>}
          <Text size="sm">Still working on {page}.</Text>
        </Line>
      </Callout>
    );
  }
  const isGetting = status === 'getting';
  return (
    <Callout kind="info" title={isGetting ? 'Updating' : 'Update ready'}>
      <Line
        action={
          <Button kind="primary" size="sm" onClick={updateNow} loading={isGetting}>
            {isGetting ? 'Getting the update' : 'Update'}
          </Button>
        }
      >
        <Text size="sm">
          Server {server}, this page {page}
        </Text>
      </Line>
    </Callout>
  );
}

function Line({ action, children }: { action: ReactNode; children: ReactNode }) {
  return (
    <Group justify="space-between" align="center" gap="sm">
      <Group gap="sm" align="baseline">
        {children}
      </Group>
      {action}
    </Group>
  );
}
