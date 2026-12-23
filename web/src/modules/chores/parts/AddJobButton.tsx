import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { OffBoard } from '@/shared/board';
import { IconButton } from '@/shared/ds';
import { useHere } from '../widgets/useHere';
import { AddJobDialog } from './AddJobDialog';

/**
A small + that opens the Add job form, for a parent only: a kid or a bare wall gets nothing. `name` is whose tile it is on; left out, it is Up for grabs.
*/
export function AddJobButton({ personId, name }: { personId?: number; name?: string }) {
  const { isParent } = useHere();
  const [isOpen, setOpen] = useState(false);
  if (!isParent) return null;
  return (
    <>
      <IconButton
        kind="ghost"
        isTouchSized
        icon={IconPlus}
        label={name === undefined ? 'Add job for anyone' : `Add job for ${name}`}
        my="calc(var(--mantine-spacing-sm) * -1)"
        onClick={() => {
          setOpen(true);
        }}
      />
      <OffBoard>
        <AddJobDialog
          opened={isOpen}
          personId={personId}
          onClose={() => {
            setOpen(false);
          }}
        />
      </OffBoard>
    </>
  );
}
