import { useState } from 'react';

/**
Sends a form once: a second submit while the first is out does nothing, `onDone` runs when the write is answered, and a refusal is kept as the server's sentence for the form to show.
*/
export function useSubmit(onDone: () => void) {
  const [refusal, setRefusal] = useState<string>();
  const [isSending, setSending] = useState(false);
  const send = async (write: () => Promise<unknown>) => {
    if (isSending) return;
    setRefusal(undefined);
    setSending(true);
    try {
      await write();
      onDone();
    } catch (error: unknown) {
      setRefusal(error instanceof Error ? error.message : 'That did not save.');
    } finally {
      setSending(false);
    }
  };
  return { send, isSending, refusal, setRefusal };
}
