import { Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Text, Title } from '@/shared/ds';
import { useCanOpen, WidgetTile } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalContainers } from './api/useGoalContainers';
import { yearOf } from './yearContainers';

function YearFace({ name, note }: { name: string; note: string }) {
  return (
    <Stack gap="xs">
      <Title order={2}>{name}</Title>
      {note === '' ? null : <Text lineClamp={3}>{note}</Text>}
    </Stack>
  );
}

/**
The year's name and note, the loud tile of the goals page. It opens Our year.
*/
export function YearTile() {
  const navigate = useNavigate();
  const canOpen = useCanOpen('/goals/year');
  const containers = useGoalContainers();
  return (
    <WidgetTile
      label="Our year"
      emphasis="lead"
      {...(canOpen && {
        onOpen: () => {
          void navigate('/goals/year');
        },
      })}
    >
      <QueryState query={containers} errorTitle="Could not load the year">
        {(list) => {
          const { year } = yearOf(list);
          return <YearFace name={year?.name ?? 'Our year'} note={year?.note ?? ''} />;
        }}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile: a year named, not the family's own.
*/
export function YearPreview() {
  return (
    <WidgetTile label="Our year" emphasis="lead">
      <YearFace name="Our year" note="What we want this year to be about." />
    </WidgetTile>
  );
}
