import { Box, Group, Stack } from '@mantine/core';
import { followedMetric, useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { OutputAsk } from '@/lib/wire';
import { MarkRow, Notice, Text, Title } from '@/shared/ds';

/**
Which budget category the year is shown for.
*/
export interface YearSettings {
  /**
  The limit it follows, or '' until a parent picks one. A link saved as
  words before shares were outputs is still read.
  */
  follow: string | OutputAsk;
}

/**
How the year is going on one limit, a mark per month: under it, or over.
*/
export function YearSoFarTile({ settings }: WidgetProperties<YearSettings>) {
  const followed = useFollowed(settings.follow);
  const metric = followedMetric(followed);
  return (
    <WidgetTile
      label="How the year is going"
      {...(metric && { hint: metric.name })}
      followed={followed}
      ifUnlinked={
        <Notice
          kind="empty"
          title="No category picked"
          detail="While arranging, set this tile to one of the budget's limits."
        />
      }
      goneTitle="That category has gone"
      goneDetail="While arranging, pick another of the budget's limits."
    >
      {(metric) => <YearMarks name={metric.name} months={metric.reading.history ?? []} />}
    </WidgetTile>
  );
}

export function YearMarks({
  name,
  months,
}: {
  name: string;
  months: readonly { label: string; value: number }[];
}) {
  if (months.length === 0) {
    return (
      <Notice kind="empty" title="No months yet" detail="The year fills in as months finish." />
    );
  }
  const stateOf = (value: number, index: number) => {
    if (index === months.length - 1) return 'now' as const;
    return value >= 100 ? ('missed' as const) : ('done' as const);
  };
  const marks = months.map((month, index) => ({
    label: month.label.slice(0, 1),
    state: stateOf(month.value, index),
  }));
  const past = marks.length - 1;
  const monthsUnder = marks.filter((mark) => mark.state === 'done').length;
  return (
    <Group gap="lg" justify="space-between" align="center">
      <Stack gap={0}>
        <Title order={3}>{`${monthsUnder} of ${past} months under`}</Title>
        <Text tone="quiet">Coral is a month that went over.</Text>
      </Stack>
      <Box flex={1} miw="60%">
        <MarkRow marks={marks} label={`Months under the limit, ${name}`} />
      </Box>
    </Group>
  );
}
