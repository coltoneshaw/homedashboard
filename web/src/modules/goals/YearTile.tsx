import { Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Text, Title } from '@/shared/ds';
import { WidgetTile } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalContainers } from './api/useGoalContainers';
import { yearOf } from './yearContainers';

/**
The year's name and note, the loud tile of the goals page. It opens Our year.
*/
export function YearTile() {
  const navigate = useNavigate();
  const containers = useGoalContainers();
  return (
    <WidgetTile
      label="Our year"
      emphasis="lead"
      onOpen={() => {
        void navigate('/goals/year');
      }}
    >
      <QueryState query={containers} errorTitle="Could not load the year">
        {(list) => {
          const { year } = yearOf(list);
          return (
            <Stack gap="xs">
              <Title order={2}>{year?.name ?? 'Our year'}</Title>
              {(year?.note ?? '') === '' ? null : <Text lineClamp={3}>{year?.note}</Text>}
            </Stack>
          );
        }}
      </QueryState>
    </WidgetTile>
  );
}
