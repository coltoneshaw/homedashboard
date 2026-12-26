import { useSession } from '@/shared/board';

/**
The grocery list's own page address, for a phone to open: the server's public address and
the page, nothing that signs anyone in. Empty when the server has no public address.
*/
export function groceriesAddress(publicUrl = ''): string {
  const base = publicUrl.trim().replace(/\/+$/, '');
  return base === '' ? '' : `${base}/meals#groceries`;
}

/**
The address "Send to my phone" shows; empty when the button is not offered.
*/
export function usePhoneAddress(): string {
  const session = useSession();
  return groceriesAddress(session.data?.publicUrl);
}
