import { Stack, Switch } from '@mantine/core';
import { ApiError } from '@/lib/api';
import type { HouseThing } from '@/lib/wire';
import { SectionHeader } from '@/shared/admin';
import { DataTable, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHouseThings, useSetNeedsPin } from './useHouseThings';

const kinds: Record<HouseThing['kind'], string> = {
  light: 'Light',
  scene: 'Scene',
  speaker: 'Speaker',
  lock: 'Door lock',
  garage: 'Garage',
  climate: 'Heating',
  switch: 'Switch',
  vacuum: 'Vacuum',
};

/**
Admin, House: which things ask for a parent's PIN. A parent marks each one;
the server has no rule of its own beyond where a new thing starts.
*/
export function HouseAdmin() {
  const things = useHouseThings();
  const set = useSetNeedsPin();
  // A PIN asked for and not given (the pad closed, or a locked screen) is not a failure to show.
  const isUnsaid =
    set.error instanceof ApiError &&
    (set.error.problemType === 'parent_needed' || set.error.status === 423);
  const failed = !isUnsaid && set.error ? set.variables.id : undefined;
  return (
    <Stack gap="xs">
      <SectionHeader
        title="Needs a PIN"
        about="Which things in the house ask for a parent’s PIN."
      />
      <QueryState query={things} errorTitle="Could not load the house">
        {(list) => (
          <DataTable
            columns={[
              {
                header: 'Thing',
                isRowHeader: true,
                cell: (thing: HouseThing) => (
                  <Stack gap={0}>
                    <Text tone={thing.isGone ? 'quiet' : 'plain'}>{thing.name}</Text>
                    {thing.room ? (
                      <Text size="sm" tone="quiet">
                        {thing.room}
                      </Text>
                    ) : null}
                    {thing.isGone ? (
                      <Text size="sm" tone="quiet">
                        Gone from Home Assistant
                      </Text>
                    ) : null}
                    {failed === thing.id && set.error ? (
                      <Text size="sm" tone="attention" role="alert">
                        {set.error.message}
                      </Text>
                    ) : null}
                  </Stack>
                ),
              },
              { header: 'Kind', cell: (thing: HouseThing) => kinds[thing.kind] },
              {
                header: 'Needs a PIN',
                cell: (thing: HouseThing) => (
                  <Switch
                    aria-label={`Needs a PIN: ${thing.name}`}
                    checked={thing.needsPin}
                    disabled={thing.isGone || (set.isPending && set.variables.id === thing.id)}
                    onChange={(event) => {
                      set.mutate({ id: thing.id, needsPin: event.currentTarget.checked });
                    }}
                  />
                ),
              },
            ]}
            rows={list}
            rowKey={(thing) => thing.id}
            minWidth={420}
            empty="Nothing from Home Assistant yet"
          />
        )}
      </QueryState>
    </Stack>
  );
}
