import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Device, DeviceCreated, DeviceInput, DeviceList, EnrollDevice } from '@/lib/wire';

/**
The enrolled screens: the wall, and every phone and laptop. Parents only.
*/
export function useDevices() {
  return useQuery({
    queryKey: qk.devices.list(),
    queryFn: () => apiJson<DeviceList>('GET', '/devices'),
    select: (list) => list.devices,
  });
}

/**
Adds a screen. The answer carries its enrol link, which is shown once.
*/
export function useCreateDevice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: DeviceInput) => apiJson<DeviceCreated>('POST', '/devices', input),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.devices.all() }),
  });
}

/**
Changes a screen. Its idle time, layout and colours ride in the session, so
that is asked for again as well: the screen being changed may be this one.
*/
export function useUpdateDevice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: number; input: DeviceInput }) =>
      apiJson<Device>('PUT', `/devices/${id}`, input),
    onSuccess: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: qk.devices.all() }),
        client.invalidateQueries({ queryKey: qk.session.all() }),
      ]),
  });
}

/**
Gives a screen a new enrol link. The old one, and the screen's sign-in, stop
working at once. When the screen is this one (`thisDeviceId`), the browser
enrols itself again with the new token straight away, so the parent doing it
is not thrown out of Admin mid-click.
*/
export function useRotateDeviceToken(thisDeviceId: number | undefined) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (id: number) => {
      const created = await apiJson<DeviceCreated>('POST', `/devices/${id}/rotate`);
      if (id === thisDeviceId) {
        const body: EnrollDevice = { token: created.token };
        await apiVoid('POST', '/session/device', body);
      }
      return created;
    },
    onSuccess: () => client.invalidateQueries({ queryKey: qk.devices.all() }),
  });
}

/**
Removes a screen: it is signed out at once and its name is free again.
*/
export function useRevokeDevice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiVoid('DELETE', `/devices/${id}`),
    onSuccess: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: qk.devices.all() }),
        client.invalidateQueries({ queryKey: qk.session.all() }),
      ]),
  });
}
