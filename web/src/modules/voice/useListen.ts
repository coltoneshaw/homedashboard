import { useChange } from '@/lib/useChange';

/**
Sends one recording (a 16 kHz mono WAV, made in memory) to be heard, and answers the words and the things
they ask for. Nothing is added. A locked wall may listen, so it never opens a PIN pad. The recording and the
answer are a person's words: the write is forgotten as it ends, and nothing here keeps the sound.
*/
export function useListen() {
  return useChange(
    'POST /voice/listen',
    // The route is typed without a body (it takes bytes); `call` sends a Blob as it is.
    (recording: Blob) => ({ body: recording }),
    { willAsk: false, gcTime: 0 },
  );
}
