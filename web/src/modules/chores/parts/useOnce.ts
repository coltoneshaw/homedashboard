import { useRef } from 'react';

/**
One guard for a write: a second press before the first is answered sends nothing. The flag is set at once, because pending state reaches the screen a beat late. `send` gets the `onSettled` that lets the next press through; pass it to the write.
*/
export function useOnce() {
  const sending = useRef(false);
  return (send: (settled: { onSettled: () => void }) => void) => {
    if (sending.current) return;
    sending.current = true;
    send({
      onSettled: () => {
        sending.current = false;
      },
    });
  };
}
