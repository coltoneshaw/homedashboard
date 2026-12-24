import { Group, Stack } from '@mantine/core';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { StarRow } from '../progress/StarRow';

interface StarBankProperties {
  /**
  The color of each star in the bank, in the order earned.
  */
  earned: readonly string[];
  /**
  How many stars the next family reward costs.
  */
  target: number;
  /**
  What the family is saving for: "a spin of the wheel".
  */
  reward: string;
}

/**
The family's stars: how many there are, who earned them, and how far the
next reward is. Yellow, because it belongs to everyone.
*/
export function StarBank({ earned, target, reward }: StarBankProperties) {
  const toGo = Math.max(target - earned.length, 0);
  return (
    <Tile tone="sun" label="Family stars" h="100%">
      <Group gap="md" align="center" wrap="nowrap">
        <Title order={1} isHeading={false}>
          {earned.length}
        </Title>
        <Stack gap={0}>
          <Title order={3} isHeading={false}>
            stars
          </Title>
          <Text>{toGo === 0 ? `Enough for ${reward}` : `${toGo} more for ${reward}`}</Text>
        </Stack>
      </Group>
      <StarRow earned={earned} total={target} />
    </Tile>
  );
}
