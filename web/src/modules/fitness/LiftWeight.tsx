import { Group, SimpleGrid, Stack } from '@mantine/core';
import { IconBackspace } from '@tabler/icons-react';
import { useState } from 'react';
import { shortDay } from '@/lib/dates';
import type { FitnessRecent, FitnessSessionSet } from '@/lib/wire';
import {
  Barbell,
  BigNumber,
  Button,
  Dialog,
  Icon,
  ListRow,
  PressRow,
  Text,
  ViewSwitcher,
  pick,
} from '@/shared/ds';
import { platesOf, tenthsText, weightOf } from './fitnessWords';
import classes from './LiftPage.module.css';
import { useChangeSessionSet, useFitnessPlates } from './useFitnessSessions';
import { padPressed, tenthsOfDraft, type PadKey } from './weightPad';

type View = 'weight' | 'history';

const views: { value: View; label: string }[] = [
  { value: 'history', label: 'History' },
  { value: 'weight', label: 'Weight' },
];

const keys: PadKey[] = ['1', '2', '3', '4', '5', '6', '7', '8', '9', '.', '0'];

/**
One set's weight: large, the plates on the bar, the lift's recent tops and a
number pad to change it. Done saves the weight on the set.
*/
export function LiftWeight({
  onClose,
  title,
  reps,
  sessionId,
  set,
  unit,
  stepTenths,
  recent,
}: {
  onClose: () => void;
  title: string;
  reps: string;
  sessionId: number;
  set: FitnessSessionSet;
  unit: string;
  stepTenths?: number;
  recent: FitnessRecent[];
}) {
  const change = useChangeSessionSet();
  const [view, setView] = useState<View>('weight');
  const [draft, setDraft] = useState(tenthsText(set.tenths));
  const [isFresh, setIsFresh] = useState(true);
  const tenths = tenthsOfDraft(draft);
  const plates = useFitnessPlates(tenths ?? 0);
  const press = (key: PadKey) => {
    setDraft(padPressed(isFresh ? '' : draft, key));
    setIsFresh(false);
  };
  const setTenths = (next: number) => {
    setDraft(tenthsText(Math.max(0, next)));
    setIsFresh(true);
  };
  return (
    <Dialog opened onClose={onClose} title={title} centered>
      <Stack gap="md">
        <Group justify="space-between" align="end">
          <BigNumber big={draft === '' ? '0' : draft} small={unit} />
          <Text tone="quiet">{reps}</Text>
        </Group>
        <div className={pick(classes, 'bar')}>
          {plates.data && (
            <Barbell
              plates={platesOf(plates.data.platesPerSideHundredths)}
              bar={weightOf(plates.data.barTenth)}
              unit={plates.data.weightUnit}
              isFilling
            />
          )}
        </div>
        <ViewSwitcher label="Show" options={views} value={view} onChange={setView} />
        {view === 'history' ? (
          <Stack gap={0}>
            {recent.length === 0 && <Text tone="quiet">Not lifted yet</Text>}
            {recent.toReversed().map((each) => (
              <PressRow
                key={each.day}
                aria-label={`Use ${tenthsText(each.topTenths)} ${unit} from ${shortDay(each.day)}`}
                onClick={() => {
                  setTenths(each.topTenths);
                  setView('weight');
                }}
              >
                <ListRow
                  name={shortDay(each.day)}
                  value={`${tenthsText(each.topTenths)} ${unit}`}
                />
              </PressRow>
            ))}
          </Stack>
        ) : (
          <>
            {stepTenths !== undefined && stepTenths > 0 && (
              <SimpleGrid cols={2} spacing="sm">
                <Button
                  kind="soft"
                  size="lg"
                  onClick={() => {
                    setTenths((tenths ?? 0) - stepTenths);
                  }}
                >
                  {`-${tenthsText(stepTenths)} ${unit}`}
                </Button>
                <Button
                  kind="soft"
                  size="lg"
                  onClick={() => {
                    setTenths((tenths ?? 0) + stepTenths);
                  }}
                >
                  {`+${tenthsText(stepTenths)} ${unit}`}
                </Button>
              </SimpleGrid>
            )}
            <SimpleGrid cols={3} spacing="sm">
              {keys.map((key) => (
                <Button
                  key={key}
                  kind="quiet"
                  size="lg"
                  onClick={() => {
                    press(key);
                  }}
                >
                  {key}
                </Button>
              ))}
              <Button
                kind="bare"
                size="lg"
                aria-label="Delete"
                onClick={() => {
                  setDraft(isFresh ? '' : draft.slice(0, -1));
                  setIsFresh(false);
                }}
              >
                <Icon of={IconBackspace} />
              </Button>
            </SimpleGrid>
          </>
        )}
        <Button
          kind="primary"
          size="xl"
          fullWidth
          disabled={tenths === undefined}
          loading={change.isPending}
          onClick={() => {
            if (tenths === undefined) return;
            change.mutate(
              { id: sessionId, n: set.n, set: { ...setInput(set), tenths } },
              { onSuccess: onClose },
            );
          }}
        >
          Done
        </Button>
      </Stack>
    </Dialog>
  );
}

function setInput(set: FitnessSessionSet) {
  return {
    done: set.done,
    isWarmup: set.isWarmup,
    ...(set.reps !== undefined && { reps: set.reps }),
    ...(set.seconds !== undefined && { seconds: set.seconds }),
  };
}
