/**
How Admin words the choices a screen and a service token have. One place, so
the table and the form say the same thing.
*/
import type { ApiToken, Device } from '@/lib/wire';

interface Choice<T extends string> {
  value: T;
  label: string;
}

export const DEVICE_KINDS: Choice<Device['kind']>[] = [
  { value: 'wall', label: 'Wall' },
  { value: 'browser', label: 'Phone or laptop' },
];

export const LAYOUT_MODES: Choice<Device['layoutMode']>[] = [
  { value: 'auto', label: 'Automatic' },
  { value: 'canvas', label: 'Wall canvas' },
  { value: 'stack', label: 'Stacked' },
];

export const COLOR_SCHEMES: Choice<Device['colorScheme']>[] = [
  { value: 'auto', label: 'Automatic' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
];

export const TOKEN_SCOPES: Choice<ApiToken['scope']>[] = [
  { value: 'read', label: 'Read only' },
  { value: 'write', label: 'Read and write' },
  { value: 'admin', label: 'Everything a parent can do' },
];

/**
The label of a value in one of the lists above.
*/
export function labelOf<T extends string>(choices: Choice<T>[], value: T): string {
  return choices.find((choice) => choice.value === value)?.label ?? value;
}
