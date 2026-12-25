import { Box } from '@mantine/core';
import { Badge, FaceRow } from '@/shared/ds';
import type { Who } from './goalLines';

/**
Whose a line is: each owner's face, or "All" for a goal of the whole family.
The faces keep their size beside the line.
*/
export function WhoMark({ owners }: { owners: readonly Who[] }) {
  return owners.length === 0 ? (
    <Badge tone="family">All</Badge>
  ) : (
    <Box flex="0 0 auto">
      <FaceRow people={owners} />
    </Box>
  );
}
