import { Group, Stack } from '@mantine/core';
import { useRef, useState } from 'react';
import type { Redemption } from '@/lib/wire';
import { useFamily, useHere, useNow } from '@/shared/board';
import { Button, Callout, Text } from '@/shared/ds';
import { useUndoRedemption } from '../api/useUndoRedemption';
import { agoWords, isUndoable } from './shop';

/**
The last thing the family's stars got, as the server sent it: "Bought today",
"Pick the movie, by Jo", what a spin won, or that it was given back. A buy
can be taken back with Undo for a while.
*/
export function BoughtLine({ last }: { last: Redemption }) {
  const family = useFamily();
  const here = useHere();
  const { today, timezone, at } = useNow();
  const undo = useUndoRedemption();
  const [refusal, setRefusal] = useState<string>();
  // Set at once, so a second tap before the answer sends nothing.
  const sending = useRef(false);
  // The choice Undo was sent for: it is offered once, and the server's answer stands.
  const [tried, setTried] = useState<number>();
  const what = last.kind === 'spin' ? 'Spin the wheel' : last.title;
  if (last.isRefunded) {
    return <Text tone="quiet">{`Given back: ${what}`}</Text>;
  }
  const who = family.people.find((person) => person.id === last.personId)?.name;
  const when = agoWords(last.at, today, timezone);
  const undoer = {
    isParent: here.person?.isKid === false,
    ...(here.person && { personId: here.person.id }),
  };
  return (
    <Stack gap="xs">
      <Text tone="quiet">{`${last.kind === 'spin' ? 'Spun' : 'Bought'} ${when}`}</Text>
      <Group gap="sm" wrap="nowrap" justify="space-between">
        <Text kind="strong">{who ? `${what}, by ${who}` : what}</Text>
        {tried !== last.id && isUndoable(last, at, undoer) ? (
          <Button
            kind="quiet"
            size="compact-sm"
            loading={undo.isPending}
            onClick={() => {
              if (sending.current) return;
              sending.current = true;
              setRefusal(undefined);
              undo.mutate(last.id, {
                onError: (failed) => {
                  setRefusal(failed.message);
                },
                onSettled: () => {
                  sending.current = false;
                  setTried(last.id);
                },
              });
            }}
          >
            Undo
          </Button>
        ) : null}
      </Group>
      {last.kind === 'spin' ? <Text tone="quiet">{`Won ${last.title}.`}</Text> : null}
      {refusal === undefined ? null : (
        <Callout kind="error" title="Not undone">
          {refusal}
        </Callout>
      )}
    </Stack>
  );
}
