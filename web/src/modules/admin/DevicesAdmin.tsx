import { useState } from 'react';
import { Badge, Button, ConfirmDialog } from '@/shared/ds';
import { CrudAdmin, rowActions } from '@/shared/admin';
import { AddDeviceDialog } from './AddDeviceDialog';
import { deviceKinds } from './adminFixtures';
import type { DeviceRow } from './adminFixtures';
import { useAdmin } from './adminStore';

const blank: DeviceRow = { id: '', name: '', kind: 'Wall', lastSeen: 'Never', isRevoked: false };

/**
Admin, Devices: the screens that are let in, and revoking one.
*/
export function DevicesAdmin() {
  const [devices, setDevices] = useAdmin('devices');
  const [revoking, setRevoking] = useState<DeviceRow>();
  const [isAdding, setIsAdding] = useState(false);
  const actions = rowActions(devices, setDevices);
  return (
    <>
      <CrudAdmin
        title="Devices"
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
                <Badge tone="plain">Revoked</Badge>
              ) : (
                <Badge tone="good">Active</Badge>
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
              kind="soft-danger"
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
        onStartAdd={() => {
          setIsAdding(true);
        }}
      />
      <AddDeviceDialog
        opened={isAdding}
        onClose={() => {
          setIsAdding(false);
        }}
      />
      <ConfirmDialog
        opened={revoking !== undefined}
        onClose={() => {
          setRevoking(undefined);
        }}
        title={revoking ? `Revoke ${revoking.name}?` : 'Revoke'}
        confirmLabel="Revoke"
        onConfirm={() => {
          if (revoking) actions.onSave({ ...revoking, isRevoked: true });
        }}
      >
        It is signed out straight away and has to be added again to get back in.
      </ConfirmDialog>
    </>
  );
}
