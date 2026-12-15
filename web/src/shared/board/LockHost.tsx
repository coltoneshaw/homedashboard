import { ParentGate } from './ParentGate';
import { useHoldLock, useLeave, useScreenLock } from './useScreenLock';

/**
Kid lock at work. While this screen is locked, any change made on it, by
any module, stops here: a parent is asked for their PIN, the change is made
as them, and they are signed out again so the next change asks again.
Nothing is drawn until a change is waiting.
*/
export function LockHost() {
  const { isHeld } = useScreenLock();
  const leave = useLeave();
  const { isAsking, answer } = useHoldLock(isHeld);
  return (
    <ParentGate
      purpose="change this on a locked screen"
      isOpen={isAsking}
      onClose={() => {
        answer(undefined);
      }}
      onUnlocked={() => {
        answer(leave);
      }}
    />
  );
}
