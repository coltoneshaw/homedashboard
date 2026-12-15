import { Badge, Button, Group, Modal, Stack, Text } from '@mantine/core';
import { useState } from 'react';
import { CrudAdmin, rowActions } from '@/shared/admin';
import { deviceKinds } from './adminFixtures';
import type { DeviceRow } from './adminFixtures';
import { useAdmin } from './adminStore';

const blank: DeviceRow = { id: '', name: '', kind: 'Wall', lastSeen: 'Never', isRevoked: false };

/**
Admin, Devices and tokens: the screens that are let in, and revoking one.
*/
export function DevicesAdmin() {
  const [devices, setDevices] = useAdmin('devices');
  const [revoking, setRevoking] = useState<DeviceRow>();
  const actions = rowActions(devices, setDevices);
  return (
    <>
      <CrudAdmin
        title="Devices and tokens"
        about="Each screen holds a token that lets it in. Revoke one and that screen is signed out."
        addLabel="Add a device"
        rows={devices}
        blank={blank}
        nameOf={(device) => device.name}
        columns={[
          { header: 'Device', cell: (device) => device.name },
          { header: 'Kind', cell: (device) => device.kind },
          { header: 'Last seen', cell: (device) => device.lastSeen },
          {
            header: 'Token',
            cell: (device) =>
              device.isRevoked ? (
                <Badge variant="default">Revoked</Badge>
              ) : (
                <Badge color="green">Active</Badge>
              ),
          },
        ]}
        fields={[
          { kind: 'text', key: 'name', label: 'Device name', isRequired: true },
          { kind: 'select', key: 'kind', label: 'Kind', options: deviceKinds },
        ]}
        rowActions={(device) =>
          device.isRevoked ? undefined : (
            <Button
              size="compact-sm"
              variant="light"
              color="red"
              aria-label={`Revoke ${device.name}`}
              onClick={() => {
                setRevoking(device);
              }}
            >
              Revoke
            </Button>
          )
        }
        {...actions}
      />
      <Modal
        opened={revoking !== undefined}
        onClose={() => {
          setRevoking(undefined);
        }}
        title={revoking ? `Revoke ${revoking.name}?` : 'Revoke'}
      >
        <Stack gap="md">
          <Text>It is signed out straight away and has to be added again to get back in.</Text>
          <Group justify="flex-end">
            <Button
              variant="default"
              onClick={() => {
                setRevoking(undefined);
              }}
            >
              Keep it
            </Button>
            <Button
              color="red"
              onClick={() => {
                if (revoking) actions.onSave({ ...revoking, isRevoked: true });
                setRevoking(undefined);
              }}
            >
              Revoke
            </Button>
          </Group>
        </Stack>
      </Modal>
    </>
  );
}
