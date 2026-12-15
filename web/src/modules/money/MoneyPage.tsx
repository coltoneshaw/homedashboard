import { Stack, ThemeIcon } from '@mantine/core';
import { IconLock } from '@tabler/icons-react';
import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import {
  Button,
  PageBar,
  PinPad,
  samplePeople,
  SchemeToggle,
  Text,
  Tile,
  Title,
} from '@/shared/ds';
import { sampleMonth } from './moneyFixtures';

/**
How the Money screen starts: the month's budget, what is waiting for a yes
over what was decided, and the money goals; under them the year so far, the
monthly check-in and the sample notice.
*/
const defaults: readonly Placement[] = [
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
  { id: 'money.approvals', widget: 'money.approvals', size: '2x1' },
  { id: 'goals.money', widget: 'goals.money', size: '2x2' },
  { id: 'money.decided', widget: 'money.decided', size: '2x1' },
  { id: 'money.year', widget: 'money.year', size: '2x1' },
  { id: 'money.checkin', widget: 'money.checkin', size: '2x1' },
  { id: 'money.notice', widget: 'money.notice', size: '2x1' },
];

/**
The Money screen, drafted on sample data. It opens locked behind the parent
PIN. Unlocked it shows the month's budget as bars against how much of the
month has gone, the money goals, what is waiting for a yes, and the year so
far. No amount of money is ever shown, locked or not: percentages, bars,
counts and words only. Unlocked it is a board of the Money widgets, which
are only ever offered on a board for the parents.
*/
export function MoneyPage() {
  const [isUnlocked, setIsUnlocked] = useState(false);
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('money', { defaults });

  return (
    <Screen
      active="/money"
      people={samplePeople}
      header={
        <PageBar
          title={`Money · ${sampleMonth.name}`}
          actions={
            <>
              {isUnlocked ? (
                <ArrangeButton
                  isArranging={isArranging}
                  onChange={setIsArranging}
                  layout={layout}
                  isParentsBoard
                />
              ) : null}
              {isUnlocked ? (
                <Button
                  leftSection={<IconLock aria-hidden />}
                  onClick={() => {
                    setIsUnlocked(false);
                  }}
                >
                  Lock
                </Button>
              ) : null}
              <SchemeToggle />
            </>
          }
        />
      }
    >
      {isUnlocked ? (
        <Board
          layout={layout}
          isArranging={isArranging}
          rows="fit"
          columns={{ base: 1, sm: 2, lg: 6 }}
        />
      ) : (
        <Stack flex={1} align="center" justify="center">
          <Tile h="auto" isRaised>
            <Stack gap="lg" align="center" ta="center" p="lg">
              <ThemeIcon size="xl" variant="default">
                <IconLock aria-hidden />
              </ThemeIcon>
              <Stack gap="xs">
                <Title order={2}>Money is for parents</Title>
                <Text tone="quiet">Tap the parent PIN to open it.</Text>
              </Stack>
              <PinPad
                onComplete={() => {
                  setIsUnlocked(true);
                }}
              />
              <Text size="sm" tone="quiet">
                Sample screen: any four numbers open it
              </Text>
            </Stack>
          </Tile>
        </Stack>
      )}
    </Screen>
  );
}
