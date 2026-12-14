import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { startLive } from '@/lib/live';
import { useSession } from '@/shared/session/useSession';

/**
Holds the live-update stream open for as long as this screen is signed in, so
a tick on one screen shows on every other. Draws nothing.
*/
export function LiveUpdates() {
  const client = useQueryClient();
  const { authenticated, version } = useSession();
  // The version this page loaded with. The session is asked for again after a
  // deploy and would then agree with the new server, and the page would never
  // reload.
  const [loadedVersion] = useState(version);

  useEffect(() => {
    if (!authenticated) return;
    return startLive({
      client,
      version: loadedVersion,
      reload: () => {
        location.reload();
      },
    });
  }, [client, authenticated, loadedVersion]);

  return null;
}
