import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, DayStrip, SidePanel, Text } from '@/shared/ds';
import type { DayStripBar } from '@/shared/ds';
import type { BoardLayout } from './boardStore';
import { useRegistry } from './registry';
import { hoursOn, scheduleWords } from './schedule';
import type { BoardTile } from './schedule';
import { ScheduleDialog } from './ScheduleDialog';
import { TileNames } from './TileNames';
import { useNow } from './useNow';

/**
One line of the panel: what it is, when it shows, and the way to change that.
*/
function When({ name, words, onChange }: { name: string; words: string; onChange: () => void }) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm">
      <Stack gap={0} miw={0}>
        <Text kind="strong" truncate="end">
          {name}
        </Text>
        <Text size="sm" tone="quiet">
          {words}
        </Text>
      </Stack>
      <Button kind="soft" aria-label={`Change when ${name} shows`} onClick={onChange}>
        Change
      </Button>
    </Group>
  );
}

/**
When this page and its tiles show, opened from More while arranging and
never by itself: today hour by hour, then the page and each tile with times,
each with a way to change them.
*/
export function SchedulePanel({
  opened,
  onClose,
  layout,
}: {
  opened: boolean;
  onClose: () => void;
  layout: BoardLayout;
}) {
  const registry = useRegistry();
  const now = useNow();
  // 'view' is the whole page; anything else is a tile's id.
  const [changing, setChanging] = useState<string>();
  const items = layout.items.filter((placement) => registry.widget(placement.widget));
  const dialog = (tiles: readonly BoardTile[]) => {
    if (changing === 'view')
      return (
        <ScheduleDialog
          subject="This whole view"
          kind="view"
          {...(layout.schedule && { schedule: layout.schedule })}
          tiles={tiles}
          onSave={(next) => {
            layout.setSchedule(next);
            setChanging(undefined);
          }}
          onClose={() => {
            setChanging(undefined);
          }}
        />
      );
    const tile = tiles.find((each) => each.id === changing);
    if (!tile) return null;
    return (
      <ScheduleDialog
        subject={tile.name}
        kind="tile"
        {...(tile.schedule && { schedule: tile.schedule })}
        selfId={tile.id}
        tiles={tiles}
        onSave={(next) => {
          layout.setTileSchedule(tile.id, next);
          setChanging(undefined);
        }}
        onClose={() => {
          setChanging(undefined);
        }}
      />
    );
  };
  return (
    <TileNames items={items} widgets={registry.widget}>
      {(tiles) => {
        const timed = tiles.filter((tile) => tile.schedule);
        const bars = timed.map((tile): DayStripBar => {
          const tone = registry.widget(
            items.find((placement) => placement.id === tile.id)?.widget ?? '',
          )?.tone;
          return {
            id: tile.id,
            label: tile.name,
            ...(tone && { tone }),
            runs: tile.schedule ? hoursOn(tile.schedule, now.today) : [],
          };
        });
        return (
          <>
            <SidePanel
              opened={opened}
              onClose={onClose}
              title="Schedule"
              name="schedule"
              width={420}
            >
              <Stack gap="lg">
                <DayStrip title="Today" hint="Hour by hour" bars={bars} now={now.minutes} />
                <When
                  name="This page"
                  words={layout.schedule ? scheduleWords(layout.schedule) : 'Always'}
                  onChange={() => {
                    setChanging('view');
                  }}
                />
                {timed.map((tile) => (
                  <When
                    key={tile.id}
                    name={tile.name}
                    words={tile.schedule ? scheduleWords(tile.schedule) : 'Always'}
                    onChange={() => {
                      setChanging(tile.id);
                    }}
                  />
                ))}
              </Stack>
            </SidePanel>
            {changing === undefined ? null : dialog(tiles)}
          </>
        );
      }}
    </TileNames>
  );
}
