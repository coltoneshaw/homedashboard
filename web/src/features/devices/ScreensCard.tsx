import { Alert, Badge, Button, Card, Group, Modal, Stack, Table, Text, Title } from '@mantine/core';
import { useState } from 'react';
import type { Device, DeviceCreated } from '@/lib/wire';
import { useSession } from '@/shared/session/useSession';
import { formatDateTime } from '@/shared/time/format';
import { ConfirmDelete } from '@/shared/ui/ConfirmDelete';
import { useSettings } from '@/shared/system/useSettings';
import { QueryState } from '@/shared/ui/QueryState';
import { DeviceForm } from './DeviceForm';
import { EnrollLink } from './EnrollLink';
import { COLOR_SCHEMES, DEVICE_KINDS, LAYOUT_MODES, labelOf } from './labels';
import { useDevices, useRevokeDevice, useRotateDeviceToken } from './useDevices';

/**
What is open over the list: nothing, the form for a new screen, the form for
one there is, or the enrol link of one just made.
*/
type Open =
  | { kind: 'none' }
  | { kind: 'add' }
  | { kind: 'edit'; device: Device }
  | { kind: 'link'; created: DeviceCreated };

const CLOSED: Open = { kind: 'none' };

function modalTitle(open: Open): string {
  switch (open.kind) {
    case 'none': {
      return '';
    }
    case 'add': {
      return 'Add a screen';
    }
    case 'edit': {
      return `Change ${open.device.name}`;
    }
    case 'link': {
      return `Enrol ${open.created.device.name}`;
    }
  }
}

/**
What a screen without an idle time of its own waits, until the household's
settings have loaded: the server's default.
*/
const DEFAULT_IDLE_SECONDS = 90;

/**
The enrolled screens: the wall and every phone and laptop. A screen is added
here and then enrolled by opening its link, or scanning its code, on it.
*/
export function ScreensCard() {
  const session = useSession();
  const devices = useDevices();
  const householdIdleSeconds = useSettings().data?.idleSeconds ?? DEFAULT_IDLE_SECONDS;
  const rotate = useRotateDeviceToken(session.deviceId);
  const revoke = useRevokeDevice();
  const [open, setOpen] = useState<Open>(CLOSED);
  const close = () => {
    setOpen(CLOSED);
  };
  const failed = rotate.isError ? rotate : revoke;

  return (
    <Card withBorder component="section" aria-labelledby="screens-title">
      <Stack gap="sm">
        <Group justify="space-between" align="flex-start">
          <div>
            <Title order={3} id="screens-title">
              Screens
            </Title>
            <Text c="dimmed" size="sm">
              Only an enrolled screen can open the dashboard. Add one, then open its link on it.
            </Text>
          </div>
          <Button
            onClick={() => {
              setOpen({ kind: 'add' });
            }}
          >
            Add a screen
          </Button>
        </Group>
        {failed.isError && (
          <Alert
            color="red"
            title="That did not work"
            role="alert"
            withCloseButton
            closeButtonLabel="Dismiss"
            onClose={failed.reset}
          >
            {failed.error.message}
          </Alert>
        )}
        <QueryState query={devices} errorTitle="Could not load the screens">
          {(list) =>
            list.length === 0 ? (
              <Text c="dimmed">No screens yet. Add the first one.</Text>
            ) : (
              <Table.ScrollContainer minWidth={760}>
                <Table
                  verticalSpacing="sm"
                  highlightOnHover
                  styles={{ th: { whiteSpace: 'nowrap' }, td: { whiteSpace: 'nowrap' } }}
                >
                  <Table.Thead>
                    <Table.Tr>
                      <Table.Th>Name</Table.Th>
                      <Table.Th>Kind</Table.Th>
                      <Table.Th>Layout</Table.Th>
                      <Table.Th>Colours</Table.Th>
                      <Table.Th>Idle time</Table.Th>
                      <Table.Th>Last seen</Table.Th>
                      <Table.Th aria-label="Actions" />
                    </Table.Tr>
                  </Table.Thead>
                  <Table.Tbody>
                    {list.map((device) => {
                      const isThisOne = device.id === session.deviceId;
                      return (
                        <Table.Tr key={device.id}>
                          <Table.Td>
                            <Group gap="xs" wrap="nowrap">
                              <Text fw={600}>{device.name}</Text>
                              {isThisOne && (
                                <Badge color="indigo" variant="light">
                                  This screen
                                </Badge>
                              )}
                            </Group>
                          </Table.Td>
                          <Table.Td>{labelOf(DEVICE_KINDS, device.kind)}</Table.Td>
                          <Table.Td>{labelOf(LAYOUT_MODES, device.layoutMode)}</Table.Td>
                          <Table.Td>{labelOf(COLOR_SCHEMES, device.colorScheme)}</Table.Td>
                          <Table.Td>
                            {device.idleSeconds === undefined
                              ? `Household (${householdIdleSeconds} s)`
                              : `${device.idleSeconds} s`}
                          </Table.Td>
                          <Table.Td>
                            {device.lastSeenAt === undefined
                              ? 'Not enrolled yet'
                              : formatDateTime(new Date(device.lastSeenAt), session.timezone)}
                          </Table.Td>
                          <Table.Td>
                            <Group gap="xs" justify="flex-end" wrap="nowrap">
                              <Button
                                variant="default"
                                size="xs"
                                aria-label={`Change ${device.name}`}
                                onClick={() => {
                                  setOpen({ kind: 'edit', device });
                                }}
                              >
                                Change
                              </Button>
                              <ConfirmDelete
                                label="New link"
                                title={`Make a new link for ${device.name}?`}
                                message={
                                  isThisOne
                                    ? 'Its old link stops working. This is the screen you are using: it stays signed in.'
                                    : 'Its old link stops working and it is signed out until the new link is opened on it.'
                                }
                                busy={rotate.isPending && rotate.variables === device.id}
                                onConfirm={() => {
                                  revoke.reset();
                                  rotate.mutate(device.id, {
                                    onSuccess: (created) => {
                                      setOpen({ kind: 'link', created });
                                    },
                                  });
                                }}
                              />
                              <ConfirmDelete
                                label="Remove"
                                title={`Remove ${device.name}?`}
                                message={
                                  isThisOne
                                    ? 'This is the screen you are using. It is signed out at once and has to be enrolled again from another screen.'
                                    : 'It is signed out at once. Its name can be used again.'
                                }
                                busy={revoke.isPending && revoke.variables === device.id}
                                onConfirm={() => {
                                  rotate.reset();
                                  revoke.mutate(device.id);
                                }}
                              />
                            </Group>
                          </Table.Td>
                        </Table.Tr>
                      );
                    })}
                  </Table.Tbody>
                </Table>
              </Table.ScrollContainer>
            )
          }
        </QueryState>
      </Stack>

      <Modal opened={open.kind !== 'none'} onClose={close} title={modalTitle(open)} centered>
        {open.kind === 'add' && (
          <DeviceForm
            householdIdleSeconds={householdIdleSeconds}
            onCreated={(created) => {
              setOpen({ kind: 'link', created });
            }}
            onDone={close}
          />
        )}
        {open.kind === 'edit' && (
          <DeviceForm
            device={open.device}
            householdIdleSeconds={householdIdleSeconds}
            onCreated={close}
            onDone={close}
          />
        )}
        {open.kind === 'link' && <EnrollLink created={open.created} onDone={close} />}
      </Modal>
    </Card>
  );
}
