import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { OffBoard, useShouldShowParentButtons } from '@/shared/board';
import { IconButton } from '@/shared/ds';
import { AddJobDialog } from './AddJobDialog';

/**
A small + that opens the Add job form, where the parent buttons show: for a
parent, and at a bare wall, where the save asks for a parent's PIN (lib/api).
A signed-in kid gets nothing. `name` is whose tile it is on; left out, it is Up for grabs.
*/
export function AddJobButton({ personId, name }: { personId?: number; name?: string }) {
  const isShown = useShouldShowParentButtons();
  const [isOpen, setOpen] = useState(false);
  if (!isShown) return null;
  return (
    <>
      <IconButton
        kind="ghost"
        isTouchSized
        icon={IconPlus}
        label={name === undefined ? 'Add a job anyone can do' : `Add a job for ${name}`}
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
