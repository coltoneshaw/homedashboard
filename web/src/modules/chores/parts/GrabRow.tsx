import type { ChoreItem } from '@/lib/wire';
import { ActionRow, Badge, Button } from '@/shared/ds';

interface GrabRowProperties {
  job: ChoreItem;
  onTake: () => void;
  /**
  A tick is on its way.
  */
  isPending?: boolean;
}

/**
A job nobody owns, with its stars and "I'll do it". Once it is done the button goes.
*/
export function GrabRow({ job, onTake, isPending = false }: GrabRowProperties) {
  return (
    <ActionRow
      label={job.title}
      aside={<Badge tone={job.isDone ? 'plain' : 'family'}>{`${job.stars} ★`}</Badge>}
      action={
        job.isDone ? null : (
          <Button kind="soft" size="sm" loading={isPending} onClick={onTake}>
            I'll do it
          </Button>
        )
      }
    />
  );
}
