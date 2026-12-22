import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import { Sheet, SpinWheel } from '@/shared/ds';
import { samplePrizes } from '../choresFixtures';

/**
The spin wheel, full screen.
*/
export function WheelSheet({ subject, onClose }: SheetProperties) {
  const [turn, setTurn] = useState(0);
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title="Spin the wheel"
      aside="One spin a week"
    >
      <Stack align="center">
        <SpinWheel
          prizes={samplePrizes}
          turn={turn}
          onSpin={() => {
            setTurn((previous) => previous + 1080 + 45);
          }}
        />
      </Stack>
    </Sheet>
  );
}
