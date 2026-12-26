import { Stack } from '@mantine/core';
import { useState } from 'react';
import { whenWords } from '@/lib/dates';
import type { PushPhone } from '@/lib/wire';
import { Badge, Button, Callout, ConfirmDialog, DataTable, FailCallout, Text } from '@/shared/ds';
import { SectionHeader } from '@/shared/admin';
import { QueryState } from '@/shared/ui/QueryState';
import { PhoneQuietHours } from './PhoneQuietHours';
import { PhoneTypes } from './PhoneTypes';
import { useHousehold } from './useHousehold';
import { usePushPhones, useRemovePushPhone } from './usePushPhones';

const serviceWords = { apple: 'Apple', google: 'Google', mozilla: 'Firefox' } as const;

/**
Admin, Phones: every phone that gets notices, whose it is, whether it gets
them now and why not, and a way to remove one; then the household's quiet
hours and which kinds of notice reach phones.
*/
export function PhonesAdmin() {
  const phones = usePushPhones();
  const household = useHousehold();
  const remove = useRemovePushPhone();
  const [asking, setAsking] = useState<PushPhone>();
  const timezone = household.data?.timezone ?? 'UTC';
  return (
    <Stack gap="md">
      <SectionHeader
        title="Phones"
        about="Phones that get notices. Each person turns them on from their own menu."
      />
      <FailCallout error={remove.error} />
      <QueryState query={phones} errorTitle="Could not load the phones">
        {(list) => (
          <Stack gap="md">
            {list.enabled ? null : (
              <Callout kind="attention" title="Phones get no notices yet">
                <Stack gap={2} component="ul" m={0} pl="md">
                  {list.missing.map((need) => (
                    <Text key={need} component="li" size="sm">
                      {need}
                    </Text>
                  ))}
                </Stack>
              </Callout>
            )}
            <DataTable
              columns={[
                { header: 'Person', cell: (phone) => phone.person },
                { header: 'Device', cell: (phone) => phone.device },
                { header: 'Through', cell: (phone) => serviceWords[phone.service] },
                {
                  header: 'Notices',
                  cell: (phone) => <NoticesBadge phone={phone} canSend={list.enabled} />,
                },
                {
                  header: 'Last sent',
                  cell: (phone) =>
                    phone.lastSentAt ? whenWords(phone.lastSentAt, timezone) : 'Never',
                },
              ]}
              rows={list.phones}
              rowKey={(phone) => String(phone.id)}
              minWidth={560}
              empty="No phone gets notices yet."
              actions={(phone) => (
                <Button
                  size="compact-sm"
                  kind="soft-danger"
                  aria-label={`Remove ${phone.device}`}
                  disabled={remove.isPending}
                  onClick={() => {
                    setAsking(phone);
                  }}
                >
                  Remove
                </Button>
              )}
            />
            {household.data?.phoneQuietHours ? (
              <PhoneQuietHours settings={household.data} hours={household.data.phoneQuietHours} />
            ) : null}
            <PhoneTypes types={list.types} />
          </Stack>
        )}
      </QueryState>
      <ConfirmDialog
        opened={asking !== undefined}
        onClose={() => {
          setAsking(undefined);
        }}
        title={asking ? `Remove ${asking.device}?` : 'Remove'}
        confirmLabel="Remove"
        kind="danger"
        onConfirm={() => {
          if (!asking || remove.isPending) return;
          remove.mutate(asking.id, {
            onSettled: () => {
              setAsking(undefined);
            },
          });
        }}
      >
        {asking
          ? `${asking.person} gets no notices on it until they turn them on there again.`
          : null}
      </ConfirmDialog>
    </Stack>
  );
}

/**
Whether one phone gets notices now: off until its person turns them on again
when the phone's service turned it away, off for all while the server cannot send.
*/
function NoticesBadge({ phone, canSend }: { phone: PushPhone; canSend: boolean }) {
  if (phone.needsTurningOnAgain) {
    return <Badge tone="attention">Needs turning on again</Badge>;
  }
  return canSend ? <Badge tone="good">On</Badge> : <Badge tone="plain">Off</Badge>;
}
