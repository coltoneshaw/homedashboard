import { Stack } from '@mantine/core';
import type { MoneyCheckin } from '@/lib/wire';
import { useOpenSheet, WidgetTile } from '@/shared/board';
import { Button, Figure, Text } from '@/shared/ds';
import {
  CHECKIN_SHEET,
  checkinMonthName,
  checkinOpensAt,
  checkinStepTitle,
  checkinTitle,
} from './checkinNames';
import { useCheckin } from './useCheckin';

function startWord(data: MoneyCheckin | undefined): string {
  if (data?.finished === true) return 'Read it';
  return data !== undefined && data.notes.length > 0 ? 'Continue' : 'Start';
}

// The big words: how many steps, where the walk stands, or that it is done.
function bigWords(data: MoneyCheckin): string {
  if (data.finished) return 'Done';
  if (data.notes.length > 0) {
    return `Step ${String(checkinOpensAt(data) + 1)} of ${String(data.steps.length)}`;
  }
  return `${String(data.steps.length)} steps`;
}

/**
The monthly check-in: what month it covers and one button to start it or read it back.
*/
export function CheckinTile() {
  const checkin = useCheckin();
  const { open } = useOpenSheet();
  const buttonWord = startWord(checkin.data);
  return (
    <WidgetTile label={checkinTitle(checkin.data?.month)} owner="family" isLight query={checkin}>
      {(data) => (
        <Stack gap="sm" justify="center" flex={1}>
          <Text kind="strong" size="xl">
            <Figure value={bigWords(data)} />
          </Text>
          <Text size="sm" tone="quiet">
            {data.finished
              ? checkinMonthName(data.month)
              : data.steps.map((name) => checkinStepTitle(name)).join(', ')}
          </Text>
          <Button
            kind={data.finished ? 'soft' : 'primary'}
            onClick={() => {
              open(CHECKIN_SHEET);
            }}
          >
            {buttonWord}
          </Button>
        </Stack>
      )}
    </WidgetTile>
  );
}
