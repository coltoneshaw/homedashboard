import { useConnectionsSaid } from './useConnections';

/**
Whether this browser can open a microphone: a secure page with `getUserMedia`.
*/
export function canOpenMicrophone(): boolean {
  return (
    typeof window !== 'undefined' &&
    globalThis.isSecureContext &&
    'mediaDevices' in navigator &&
    typeof (navigator.mediaDevices as MediaDevices | undefined)?.getUserMedia === 'function'
  );
}

/**
Whether Talk may be drawn: the server's hearing is set up (`hear` is ready or connected) and this
browser can open a microphone. Until the server answers, or when it says nothing of `hear`, it is
no: a Talk button that cannot listen is never shown.
*/
export function useCanListen(): boolean {
  const states = useConnectionsSaid();
  const hear = states?.find((state) => state.key === 'hear')?.state;
  return (hear === 'ready' || hear === 'connected') && canOpenMicrophone();
}
