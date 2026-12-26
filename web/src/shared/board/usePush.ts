import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PushSubscribe } from '@/lib/wire';
import { isSameKey, keyBytes, pushSupport } from './pushSupport';
import type { PushSupport } from './pushSupport';

const WORKER = '/sw.js';

/**
This browser's push subscription, if it has one. Nothing is registered here.
*/
async function heldSubscription(): Promise<PushSubscription | null> {
  const registration = await navigator.serviceWorker.getRegistration('/');
  return (await registration?.pushManager.getSubscription()) ?? null;
}

/**
Where this phone stands, as the screen draws it.

- `none`: nothing to draw.
- `iphoneTab`: the line on how to add it to the Home Screen.
- `denied`: notices were refused here; they come back only from the phone's settings.
- `off`: "Notify this phone".
- `on`: "Stop notices on this phone".
*/
export type PhoneState = 'none' | 'iphoneTab' | 'denied' | 'off' | 'on';

/**
Whether this browser's subscription matches the server: it has one, made
with the server's key now. A subscription with an old key counts as none.
*/
function useThisBrowser(support: PushSupport, key: string | undefined) {
  return useQuery({
    queryKey: qk.push.sub('this-browser', { key: key ?? '' }),
    queryFn: async () => {
      const held = await heldSubscription();
      return (
        key !== undefined && held !== null && isSameKey(held.options.applicationServerKey, key)
      );
    },
    enabled: support === 'yes' && key !== undefined,
    retry: false,
  });
}

/**
Phone notices on this browser: where it stands, and turning them on and off.
Ask it only where a person is signed in on a browser device; it reads
GET /push only then.
*/
export function usePush(isAsked: boolean) {
  const [support] = useState(pushSupport);
  const [permission, setPermission] = useState<NotificationPermission | undefined>(() =>
    support === 'yes' && 'Notification' in globalThis ? Notification.permission : undefined,
  );
  const server = useQuery({
    queryKey: qk.push.all(),
    queryFn: ({ signal }) => api('GET /push', { signal }),
    enabled: isAsked && support !== 'no',
    retry: false,
  });
  const key = server.data?.publicKey;
  const browser = useThisBrowser(support, key);
  /*
  What it sends is the phone's address and keys: nothing is kept after. Both
  go now or fail now, never held offline to be sent later under another reader.
  */
  const subscribe = useChange('PUT /push/subscription', (body: PushSubscribe) => ({ body }), {
    gcTime: 0,
    networkMode: 'always',
  });
  const unsubscribe = useChange('DELETE /push/subscription', undefined, { networkMode: 'always' });

  const state = ((): PhoneState => {
    if (!isAsked || support === 'no' || server.data?.enabled !== true) return 'none';
    if (support === 'iphoneTab') return 'iphoneTab';
    if (permission === 'denied') return 'denied';
    return permission === 'granted' && server.data.thisPhone.subscribed && browser.data === true
      ? 'on'
      : 'off';
  })();

  /**
  Asks the person, then subscribes with the server's key and tells the
  server. Called only from their tap.
  */
  async function subscribeHere() {
    if (key === undefined) return;
    const answer = await Notification.requestPermission();
    setPermission(answer);
    if (answer !== 'granted') return;
    await navigator.serviceWorker.register(WORKER, { scope: '/' });
    const registration = await navigator.serviceWorker.ready;
    const held = await registration.pushManager.getSubscription();
    // One made with an old key gets nothing: it goes, and a new one is made.
    if (held !== null && !isSameKey(held.options.applicationServerKey, key))
      await held.unsubscribe();
    const made =
      held !== null && isSameKey(held.options.applicationServerKey, key)
        ? held
        : await registration.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: keyBytes(key),
          });
    const { endpoint, keys } = made.toJSON();
    await subscribe.mutateAsync({
      endpoint: endpoint ?? made.endpoint,
      keys: { p256dh: keys?.['p256dh'] ?? '', auth: keys?.['auth'] ?? '' },
    });
    await browser.refetch();
  }

  /**
  Tells the server first, then drops the browser's subscription.
  */
  async function unsubscribeHere() {
    await unsubscribe.mutateAsync();
    const held = await heldSubscription();
    await held?.unsubscribe();
    await browser.refetch();
  }

  const [hasFailed, setHasFailed] = useState(false);
  const run = (change: () => Promise<void>) => async () => {
    setHasFailed(false);
    try {
      await change();
    } catch {
      setHasFailed(true);
    }
  };

  return {
    state,
    turnOn: run(subscribeHere),
    turnOff: run(unsubscribeHere),
    hasFailed,
    isBusy: subscribe.isPending || unsubscribe.isPending,
  };
}

/**
Closes what this app's worker has shown. A browser that cannot list them is
left as it is.
*/
async function closeShown() {
  try {
    const registration = await navigator.serviceWorker.getRegistration('/');
    const shown = registration === undefined ? [] : await registration.getNotifications();
    for (const notice of shown) notice.close();
  } catch {
    // Nothing to close.
  }
}

/**
Closes every notice this app has shown on this phone when the app opens or
comes back to the front: what it said is on the screen now.
*/
export function useClearShownNotices() {
  useEffect(() => {
    if (pushSupport() !== 'yes') return;
    const clear = () => {
      if (document.visibilityState !== 'visible') return;
      void closeShown();
    };
    clear();
    document.addEventListener('visibilitychange', clear);
    return () => {
      document.removeEventListener('visibilitychange', clear);
    };
  }, []);
}
