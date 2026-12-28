import { Box, Popover, Stack, VisuallyHidden } from '@mantine/core';
import { useId, useState } from 'react';
import {
  updateNow,
  useIsUpdateOverdue,
  useUpdateFailure,
  useUpdateStatus,
  useVersions,
} from '@/lib/newVersion';
import { Button, Text } from '@/shared/ds';

const WORDS = { idle: 'Update', getting: 'Getting the update' } as const;

/**
The Update button and what it says: Update, then "Getting the update" while
the new version comes down, or "Update failed" if its tries did not bring it
whole. The header stays one line: why it failed is the button's description,
and pressed it shows why, that this page keeps working, and Try again. A
screen reader hears each change once.
*/
function UpdateAction({ size }: { size: 'sm' }) {
  const status = useUpdateStatus();
  const why = useUpdateFailure();
  const { page } = useVersions();
  const [isOpen, setOpen] = useState(false);
  const whyId = useId();
  if (status !== 'failed') {
    return (
      <Box role="status">
        <Button kind="soft" size={size} onClick={updateNow}>
          {WORDS[status]}
        </Button>
      </Box>
    );
  }
  return (
    <Box role="status">
      <Popover position="bottom-end" shadow="md" withinPortal opened={isOpen} onChange={setOpen}>
        <Popover.Target>
          <Button
            kind="soft"
            size={size}
            aria-describedby={whyId}
            aria-expanded={isOpen}
            onClick={() => {
              setOpen((was) => !was);
            }}
          >
            Update failed
          </Button>
        </Popover.Target>
        <VisuallyHidden id={whyId}>{why}</VisuallyHidden>
        <Popover.Dropdown>
          <Stack gap="xs">
            <Text size="sm">{why}</Text>
            <Text size="sm" tone="quiet">
              Still working on {page}.
            </Text>
            <Button
              kind="soft"
              size={size}
              onClick={() => {
                setOpen(false);
                updateNow();
              }}
            >
              Try again
            </Button>
          </Stack>
        </Popover.Dropdown>
      </Popover>
    </Box>
  );
}

/**
Shown in the header only when a new version has waited more than a
minute for a quiet moment to reload in.
*/
export function UpdateButton() {
  return useIsUpdateOverdue() ? <UpdateAction size="sm" /> : null;
}
