import { Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Text, Title } from '@/shared/ds';
import { WidgetTile } from '@/shared/board';
import { sampleYear } from './goalsFixtures';

/**
The family's word for the year, the loud tile of the goals page. It opens Our year.
*/
export function YearTile() {
  const navigate = useNavigate();
  return (
    <WidgetTile
      label={`Our word for ${sampleYear.year}`}
      emphasis="lead"
      onOpen={() => {
        void navigate('/goals/year');
      }}
    >
      <Stack gap="xs">
        <Title order={2}>{sampleYear.word}</Title>
        <Text lineClamp={3}>{sampleYear.question}</Text>
      </Stack>
    </WidgetTile>
  );
}
