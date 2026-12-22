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
}

/**
The PIN pad every gate shares. A try is sent once, and while it is being
checked the keys are off and no second try starts, so a quick double entry
cannot count as an extra wrong guess. The server's refusal shows under the dots.
*/
export function PinAsk({ start, who, onSignedIn }: PinAskProperties) {
  return (
    <PinPad
      isBusy={start.isPending}
      {...(start.error ? { error: start.error.message } : {})}
      onComplete={(pin) => {
        if (start.isPending) return;
        start.mutate({ ...who, pin }, onSignedIn ? { onSuccess: onSignedIn } : undefined);
      }}
    />
  );
}
