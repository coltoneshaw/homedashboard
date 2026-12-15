import { Button } from '@mantine/core';
import { IconLayoutDashboard } from '@tabler/icons-react';

interface ArrangeButtonProperties {
  isArranging: boolean;
  onChange: (isArranging: boolean) => void;
}

/**
Turns arranging on and off for the board on this screen.
*/
export function ArrangeButton({ isArranging, onChange }: ArrangeButtonProperties) {
  return (
    <Button
      variant={isArranging ? 'filled' : 'default'}
      aria-pressed={isArranging}
      leftSection={<IconLayoutDashboard aria-hidden />}
      onClick={() => {
        onChange(!isArranging);
      }}
    >
      {isArranging ? 'Done arranging' : 'Arrange'}
    </Button>
  );
}
