import { useState } from 'react';
import { PinPad } from '@/shared/ds';
import type { Session, StartPinSession } from '@/lib/wire';
import type { useStartPin } from './useSession';

interface PinAskProperties {
  /**
  The sign-in the gate holds, from `useStartPin()`. The gate keeps it so it can reset it when it closes.
  */
  start: ReturnType<typeof useStartPin>;
  /**
  Who the PIN must belong to: one person, or any parent.
  */
  who: Omit<StartPinSession, 'pin'>;
  /**
  Called with the server's answer once the PIN is accepted.
  */
  onSignedIn?: (session: Session) => void;
  /**
  Called with the server's refusal, for a gate whose words depend on it.
  */
  onRefused?: (error: Error) => void;
}

/**
The PIN pad every gate shares. A try is sent once, and while it is being
checked the keys are off and no second try starts, so a quick double entry
cannot count as an extra wrong guess. The server's refusal shows under the dots.
A PIN lives for one call: once the server has answered, the sign-in is reset,
so what was tapped is nowhere in the mutation cache, right or wrong.
*/
export function PinAsk({ start, who, onSignedIn, onRefused }: PinAskProperties) {
  const [refusal, setRefusal] = useState<string>();
  return (
    <PinPad
      isBusy={start.isPending}
      {...(refusal === undefined ? {} : { error: refusal })}
      onComplete={(pin) => {
        if (start.isPending) return;
        setRefusal(undefined);
        start.mutate(
          { ...who, pin },
          {
            onSuccess: (session) => {
              start.reset();
              onSignedIn?.(session);
            },
            onError: (error) => {
              start.reset();
              setRefusal(error.message);
              onRefused?.(error);
            },
          },
        );
      }}
    />
  );
}
