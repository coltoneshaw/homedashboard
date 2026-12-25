import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PersonInput, SetPin, SettingsInput } from '@/lib/wire';

/**
Moves setup to a step, or saves the Household step's name and zone with it. The
server tells the settings topics, so the session is read again.
*/
export function useSaveSetup() {
  return useChange('PUT /settings', (given: SettingsInput) => ({ body: given }));
}

/**
The people so far, for the Family step.
*/
export function useSetupPeople() {
  return useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people'),
  });
}

/**
The screens, to find this one for the This screen step.
*/
export function useSetupDevices() {
  return useQuery({
    queryKey: qk.devices.list(),
    queryFn: () => api('GET /devices'),
  });
}

/**
Adds one person. A parent's PIN is set after, with its own call.
*/
export function useAddPerson() {
  return useChange('POST /people', (given: PersonInput) => ({ body: given }));
}

/**
Sets a parent's PIN. It rides in the request only.
*/
export function useSetPersonPin() {
  return useChange(
    'PUT /people/{id}/pin',
    (given: SetPin & { id: number }) => ({ path: { id: given.id }, body: { pin: given.pin } }),
    { gcTime: 0 },
  );
}

/**
Renames this screen and says what it is.
*/
export function useUpdateScreen() {
  return useChange(
    'PUT /devices/{id}',
    (given: {
      id: number;
      name: string;
      kind: 'wall' | 'browser';
      layoutMode: 'auto' | 'canvas' | 'stack';
      colorScheme: 'auto' | 'light' | 'dark';
    }) => ({
      path: { id: given.id },
      body: {
        name: given.name,
        kind: given.kind,
        layoutMode: given.layoutMode,
        colorScheme: given.colorScheme,
      },
    }),
  );
}
