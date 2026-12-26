/**
What this browser can do with phone notices.

- `yes`: a secure page with a service worker and the Push API.
- `iphoneTab`: an iPhone or iPad in a Safari tab. Push works there only from
  the Home Screen, so the screen says how to put it there.
- `no`: nothing to offer.
*/
export type PushSupport = 'yes' | 'iphoneTab' | 'no';

/**
Whether this is an iPhone or iPad (an iPad says it is a Mac with touch).
*/
function isApplePhone(): boolean {
  const agent = navigator.userAgent;
  return (
    /iPhone|iPad|iPod/.test(agent) || (agent.includes('Macintosh') && navigator.maxTouchPoints > 1)
  );
}

/**
Whether the page runs as an app opened from the Home Screen.
*/
function isFromHomeScreen(): boolean {
  return (
    matchMedia('(display-mode: standalone)').matches ||
    (navigator as Navigator & { standalone?: boolean }).standalone === true
  );
}

/**
What this browser can do with phone notices, read once from the browser.
*/
export function pushSupport(): PushSupport {
  if (typeof window === 'undefined') return 'no';
  const canPush =
    globalThis.isSecureContext && 'serviceWorker' in navigator && 'PushManager' in globalThis;
  if (canPush) return 'yes';
  return isApplePhone() && !isFromHomeScreen() ? 'iphoneTab' : 'no';
}

/**
The server's public key (base64url) as the bytes a subscription carries.
*/
export function keyBytes(key: string): Uint8Array<ArrayBuffer> {
  const base64 = key.replaceAll('-', '+').replaceAll('_', '/');
  const text = atob(base64 + '='.repeat((4 - (base64.length % 4)) % 4));
  const bytes = new Uint8Array(new ArrayBuffer(text.length));
  for (let index = 0; index < text.length; index++) bytes[index] = text.codePointAt(index) ?? 0;
  return bytes;
}

/**
Whether a subscription was made with this key. One made with an old key gets
nothing from the server any more.
*/
export function isSameKey(held: ArrayBuffer | null, key: string): boolean {
  if (held === null) return false;
  const want = keyBytes(key);
  const have = new Uint8Array(held);
  return have.length === want.length && have.every((byte, index) => byte === want[index]);
}
