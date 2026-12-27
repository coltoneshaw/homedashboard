import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { Schedule, ShowWhen, ShownState } from '@/lib/wire';
import { Badge, Button, Callout, Dialog, Panel, pick, Text } from '@/shared/ds';
import classes from './ScheduleDialog.module.css';
import type { TileWhen } from './widget';
import { scheduleWords, shownWords, standIns } from './schedule';
import type { BoardTile } from './schedule';
import { ShowWhenPanel } from './ShowWhenPanel';
import { draftOf, isAmountTest, showWhenOf } from './showWhenDraft';
import { WeekGridPainter } from './WeekGridPainter';

interface ScheduleDialogProperties {
  /**
  What the times are for, in the title: "Leave times", "this view".
  */
  subject: string;
  /**
  A tile or a widget has a say in what happens while it is off; a whole view
  has only hours.
  */
  kind: 'tile' | 'widget' | 'view';
  /**
  The times it has now. Left out, it is always shown.
  */
  schedule?: Schedule;
  /**
  The number a tile shows only when, if it has one. Only a tile has one.
  */
  showWhen?: ShowWhen;
  /**
  Whether the server shows the tile right now, when it hid or kept it: said
  at the top.
  */
  shown?: ShownState;
  /**
  The id of the tile being set, so it can never be picked to stand in for itself.
  */
  selfId?: string;
  /**
  Every tile on the board, for the picker and for the list of what else is scheduled.
  */
  tiles?: readonly BoardTile[];
  /**
  The thing being set, drawn on the left.
  */
  children?: ReactNode;
  /**
  Keeps the times and the number it shows only when; with neither given it
  is always shown.
  */
  onSave: (when: TileWhen) => void;
  onClose: () => void;
}

const WEEK = () => Array.from({ length: 7 }, () => 0);

/**
"When should this show?": always, or the days and hours a parent paints on a
week, and what the board does while it is off. It works the same on a tile,
a widget and a whole view. Nothing is kept until Save; leaving keeps nothing.
*/
export function ScheduleDialog({
  subject,
  kind,
  schedule,
  showWhen,
  shown,
  selfId,
  tiles = [],
  children,
  onSave,
  onClose,
}: ScheduleDialogProperties) {
  const [isTimed, setIsTimed] = useState(schedule !== undefined);
  const [hours, setHours] = useState<number[]>(schedule ? [...schedule.hours] : WEEK());
  const [whileOff, setWhileOff] = useState<'closeUp' | 'replace'>(
    (schedule?.whileOff ?? showWhen?.whileOff) === 'replace' ? 'replace' : 'closeUp',
  );
  const [replaceWith, setReplaceWith] = useState(schedule?.replaceWith ?? showWhen?.replaceWith);
  const [when, setWhen] = useState(() => draftOf(showWhen));
  const isWhen = kind === 'tile' && when.key !== '';
  const choices = standIns(selfId, tiles);
  const others = tiles.filter((tile) => tile.schedule && tile.id !== selfId);
  const shownSaid = shownWords(shown);
  const isPainted = hours.some((mask) => mask !== 0);
  const hasStandIn = replaceWith !== undefined && choices.some((tile) => tile.id === replaceWith);
  const isOffSet = kind === 'view' || whileOff === 'closeUp' || hasStandIn;
  const isWhenSet = !isWhen || !isAmountTest(when.test) || when.value !== undefined;
  const isReady = (!isTimed || isPainted) && ((!isTimed && !isWhen) || isOffSet) && isWhenSet;
  const save = () => {
    const off =
      whileOff === 'replace' && replaceWith !== undefined
        ? { whileOff, replaceWith }
        : { whileOff: 'closeUp' as const };
    const times = isTimed ? (kind === 'view' ? { hours } : { hours, ...off }) : undefined;
    const showWhen = isWhen ? showWhenOf(when, off) : undefined;
    onSave({ ...(times && { schedule: times }), ...(showWhen && { showWhen }) });
  };
  return (
    <Dialog opened onClose={onClose} title="When should this show?" size="auto" centered>
      <Box className={pick(classes, 'layout')}>
        <Stack gap="md" className={pick(classes, 'subject')}>
          <Text kind="strong">{subject}</Text>
          {children}
        </Stack>
        <Stack gap="md" className={pick(classes, 'week')}>
          {shownSaid ? (
            <Callout kind={shown?.state === 'hidden' ? 'info' : 'attention'} title={shownSaid} />
          ) : null}
          <Group gap="sm">
            <Button
              kind={isTimed ? 'quiet' : 'primary'}
              aria-pressed={!isTimed}
              onClick={() => {
                setIsTimed(false);
              }}
            >
              Always
            </Button>
            <Button
              kind={isTimed ? 'primary' : 'quiet'}
              aria-pressed={isTimed}
              onClick={() => {
                setIsTimed(true);
              }}
            >
              Only at set times
            </Button>
          </Group>
          {isTimed ? (
            <>
              <WeekGridPainter hours={hours} onChange={setHours} />
              <Group gap="sm">
                {isPainted ? (
                  <Badge tone="family" size="lg">
                    {scheduleWords({ hours })}
                  </Badge>
                ) : (
                  <Text tone="quiet">Paint days and hours on the grid.</Text>
                )}
                <Button
                  kind="quiet"
                  disabled={!isPainted}
                  onClick={() => {
                    setHours(WEEK());
                  }}
                >
                  Clear
                </Button>
              </Group>
            </>
          ) : (
            isWhen || <Text tone="quiet">It shows all day, every day.</Text>
          )}
          <Box className={pick(classes, 'conditions')}>
            {kind === 'tile' ? <ShowWhenPanel draft={when} onChange={setWhen} /> : null}
            {kind === 'view' || (!isTimed && !isWhen) ? null : (
              <Panel kind="fill" p="md">
                <Text kind="label" size="sm">
                  When it is off
                </Text>
                <Group gap="sm" mt="xs">
                  <Button
                    kind={whileOff === 'closeUp' ? 'primary' : 'quiet'}
                    aria-pressed={whileOff === 'closeUp'}
                    onClick={() => {
                      setWhileOff('closeUp');
                    }}
                  >
                    Others close up
                  </Button>
                  <Button
                    kind={whileOff === 'replace' ? 'primary' : 'quiet'}
                    aria-pressed={whileOff === 'replace'}
                    onClick={() => {
                      setWhileOff('replace');
                    }}
                  >
                    Another tile shows
                  </Button>
                </Group>
                {whileOff === 'replace' ? (
                  <Box mt="sm" role="group" aria-label="Which tile shows in its place">
                    {choices.length === 0 ? (
                      <Text tone="quiet">There is no other tile on this board.</Text>
                    ) : (
                      <Group gap="xs">
                        {choices.map((tile) => (
                          <Button
                            key={tile.id}
                            kind={replaceWith === tile.id ? 'primary' : 'quiet'}
                            aria-pressed={replaceWith === tile.id}
                            onClick={() => {
                              setReplaceWith(tile.id);
                            }}
                          >
                            {tile.name}
                          </Button>
                        ))}
                      </Group>
                    )}
                  </Box>
                ) : null}
              </Panel>
            )}
          </Box>
        </Stack>
        <Stack gap="xs" className={pick(classes, 'others')}>
          <Text kind="label" size="sm">
            Everything scheduled
          </Text>
          {others.length === 0 ? <Text tone="quiet">Nothing else has times.</Text> : null}
          {others.map((other) => (
            <Panel key={other.id} kind="plain" p="sm">
              <Text kind="strong">{other.name}</Text>
              <Text size="sm" tone="quiet">
                {other.schedule ? scheduleWords(other.schedule) : ''}
              </Text>
            </Panel>
          ))}
        </Stack>
      </Box>
      <Group justify="flex-end" mt="md">
        <Button kind="quiet" onClick={onClose}>
          Cancel
        </Button>
        <Button kind="primary" disabled={!isReady} onClick={save}>
          Save
        </Button>
      </Group>
    </Dialog>
  );
}
