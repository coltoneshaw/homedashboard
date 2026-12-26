import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useChange } from '@/lib/useChange';
import type { PhoneQuietHours, PushType, Settings } from '@/lib/wire';
import { moduleSettingsQuery } from '@/shared/board';

/**
Saves the household's quiet hours for phones. The server takes every setting
at once, so the others go back as they were read; the place is left out, so
the stored one is kept.
*/
export function useSaveQuietHours() {
  return useChange(
    'PUT /settings',
    ({ held, hours }: { held: Settings; hours: PhoneQuietHours }) => ({
      body: {
        householdName: held.householdName,
        timezone: held.timezone,
        resetWeekday: held.resetWeekday,
        dinnerTime: held.dinnerTime,
        idleSeconds: held.idleSeconds,
        phoneQuietHours: hours,
      },
    }),
  );
}

interface TypeSwitch {
  type: PushType;
  settings: Record<string, unknown>;
}

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

/**
Turns one notice type on or off for phones. The switch lives in its module's
settings, under `phone`. The server merges at the top level, so `phone` is
one key it replaces whole: the stored switches are read fresh and sent back
with only this one changed.
*/
export function useSwitchPhoneType() {
  const client = useQueryClient();
  const change = useChange('PUT /modules/{id}/settings', ({ type, settings }: TypeSwitch) => ({
    path: { id: type.module },
    body: { settings },
  }));
  const [readError, setReadError] = useState<Error | null>(null);
  const turn = async (type: PushType, isOn: boolean) => {
    setReadError(null);
    let stored;
    try {
      stored = await client.query({ ...moduleSettingsQuery(type.module), staleTime: 0 });
    } catch (error: unknown) {
      setReadError(error instanceof Error ? error : new Error(String(error)));
      return;
    }
    const settings = isRecord(stored.settings) ? stored.settings : {};
    const phone = isRecord(settings['phone']) ? settings['phone'] : {};
    change.mutate({
      type,
      settings: { ...settings, phone: { ...phone, [type.type]: isOn } },
    });
  };
  return { ...change, error: change.error ?? readError, turn };
}
