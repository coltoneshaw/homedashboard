import { IconLock } from '@tabler/icons-react';
import { useNavigate } from 'react-router';
import { Button, Icon, Text } from '@/shared/ds';
import { WidgetTile } from '@/shared/board';

/**
Says there is more behind the parent PIN: the server sends one bit, never a
count or a name, and the board places this tile only when it is set.
*/
export function KeptTile() {
  const navigate = useNavigate();
  return (
    <WidgetTile label="Behind the parent PIN" emphasis="quiet">
      <Text kind="strong">More goals for the parents</Text>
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
