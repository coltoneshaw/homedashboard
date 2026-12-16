import { IconLock } from '@tabler/icons-react';
import { useNavigate } from 'react-router';
import { Button, Text, Icon } from '@/shared/ds';
import { useFrame, WidgetTile } from '@/shared/board';
import { useGoals } from './goalsStore';

/**
How many goals are kept behind the parent PIN: counted on the wall, never
drawn there. On one person's board it counts theirs. With none, there is no tile.
*/
export function KeptTile() {
  const navigate = useNavigate();
  const { goals } = useGoals();
  const personId = useFrame()?.personId;
  const kept = goals.filter(
    (goal) =>
      goal.isParentsOnly === true && (personId === undefined || goal.ownerIds.includes(personId)),
  ).length;
  if (kept === 0) return null;
  return (
    <WidgetTile label="Behind the parent PIN" emphasis="quiet">
      <Text kind="strong">
        {kept === 1 ? '1 goal kept for the parents' : `${kept} goals kept for the parents`}
      </Text>
      <Button
        kind="quiet"
        mt="auto"
        leftSection={<Icon of={IconLock} />}
        onClick={() => {
          void navigate('/money');
        }}
      >
        Open Money
      </Button>
    </WidgetTile>
  );
}
