import { Badge, FaceRow } from '@/shared/ds';
import type { Who } from './goalLines';

/**
Whose a line is: each owner's face, or "All" for a goal of the whole family.
*/
export function WhoMark({ owners }: { owners: readonly Who[] }) {
  return owners.length === 0 ? <Badge tone="family">All</Badge> : <FaceRow people={owners} />;
}
