import { useSession } from '@/shared/board';

// A host a phone cannot reach: localhost and the loopback addresses.
function isLoopback(host: string): boolean {
  const name = host.toLowerCase().replaceAll(/^\[|\]$/g, '');
  return (
    name === 'localhost' || name.endsWith('.localhost') || name === '::1' || name.startsWith('127.')
  );
}

// The grocery list's own page address, or '' when there is none a phone could
// open: no public address set, or one that points back at the server itself.
export function groceriesAddress(publicUrl = ''): string {
  const base = publicUrl.trim().replace(/\/+$/, '');
  if (base === '') return '';
  try {
    if (isLoopback(new URL(base).hostname)) return '';
  } catch {
    return '';
  }
  return `${base}/meals#groceries`;
}

// The address to put in the code, or '' when the button is not offered.
export function usePhoneAddress(): string {
  const session = useSession();
  return groceriesAddress(session.data?.publicUrl);
}
