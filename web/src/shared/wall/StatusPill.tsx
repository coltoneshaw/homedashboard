import type { GoalStatus } from '@/lib/wire';
import { Pill } from './Pill';

const TONES = { ok: 'surface', push: 'accent', over: 'coral' } as const;

interface StatusPillProperties {
  status: GoalStatus;
  size?: 'sm' | 'md' | 'lg';
}

/**
How a goal is going: white when fine, the accent when it needs a push, coral
when it is over. The server decides which; this only draws it.
*/
export function StatusPill({ status, size = 'md' }: StatusPillProperties) {
  return (
    <Pill tone={TONES[status.tone]} size={size}>
      {status.label}
    </Pill>
  );
}
