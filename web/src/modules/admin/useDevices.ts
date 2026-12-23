import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { Device, DeviceInput } from '@/lib/wire';

/**
The screens that are let in, as the server sends them.
*/
export function useDevices() {
  return useQuery({
    queryKey: qk.devices.list(),
    queryFn: () => api('GET /devices'),
    retry: false,
  });
}

/**
What a rename sends: the server replaces the whole record, so every other
setting goes back as it was read.
*/
function inputOf(device: Device, name: string): DeviceInput {
  return {
    name,
    kind: device.kind,
    layoutMode: device.layoutMode,
    colorScheme: device.colorScheme,
    ...(device.idleSeconds !== undefined && { idleSeconds: device.idleSeconds }),
  };
}

/**
Signs a screen out for good: its token stops working, and it has to be
added again to get back in.
*/
export function useRevokeDevice() {
  return useChange('DELETE /devices/{id}', (id: number) => ({ path: { id } }));
}

/**
Renames a screen.
*/
export function useRenameDevice() {
  return useChange('PUT /devices/{id}', ({ device, name }: { device: Device; name: string }) => ({
    path: { id: device.id },
    body: inputOf(device, name),
  }));
}

/**
Gives a screen a new token. The old one stops working, and the answer
carries the link to open on the screen, which is shown once.
*/
export function useRotateDevice() {
  return useChange('POST /devices/{id}/rotate', (id: number) => ({ path: { id } }));
}

/**
Opens PIN sign-in again on a screen that took too many wrong PINs.
*/
export function useUnlockDevicePin() {
  return useChange('POST /devices/{id}/pin-unlock', (id: number) => ({ path: { id } }));
}
