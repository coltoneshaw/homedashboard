import { IconPlane } from '@tabler/icons-react';
import { useState } from 'react';
import { ConfirmDialog, IconButton, Text } from '@/shared/ds';
import { useCanSetAway, useSetAway } from './away/useAway';
import { useSession } from './useSession';

/**
Away, beside kid lock at the top of every wall screen (in More on a phone).
Tapped and confirmed, the house is away: every wall shows only the clock
until a parent's PIN turns it off there, in Admin or here on a phone.
*/
export function AwayButton() {
  const canSet = useCanSetAway();
  const isAway = useSession().data?.away === true;
  const awayChange = useSetAway();
  const [isAsking, setAsking] = useState(false);
  if (!canSet) return null;
  return (
    <>
      <IconButton
        kind="soft"
        size="md"
        label={isAway ? 'Away is on. Turn it off' : 'Away'}
        icon={IconPlane}
        isActive={isAway}
        disabled={awayChange.isPending}
        onClick={() => {
          if (isAway) awayChange.mutate(false);
          else setAsking(true);
        }}
      />
      <ConfirmDialog
        opened={isAsking}
        onClose={() => {
          setAsking(false);
        }}
        title="Turn on away?"
        confirmLabel="Turn on away"
        kind="primary"
        onConfirm={() => {
          setAsking(false);
          awayChange.mutate(true);
        }}
      >
        <Text>Every wall shows only the clock. A parent&apos;s PIN turns it off.</Text>
      </ConfirmDialog>
    </>
  );
}
