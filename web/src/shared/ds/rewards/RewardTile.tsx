import { Group, Stack } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';

interface RewardTileProperties {
  title: string;
  /**
  A short line: "Friday night, you choose".
  */
  detail?: string;
  /**
  What it costs, in stars.
  */
  cost: number;
  /**
  How many stars there are to spend.
  */
  balance: number;
  onRedeem: () => void;
}

/**
One thing stars can buy. The button is only live when there are enough
stars; otherwise it says how many more are needed.
*/
export function RewardTile({ title, detail, cost, balance, onRedeem }: RewardTileProperties) {
  const short = cost - balance;
  return (
    <Panel p="lg" h="100%">
      <Stack gap="sm" h="100%" justify="space-between">
        <Stack gap="xs">
          <Group justify="space-between" wrap="nowrap" align="flex-start">
            <Title order={4}>{title}</Title>
            <Badge tone="family">{`${cost} ★`}</Badge>
          </Group>
          {detail ? (
            <Text size="sm" tone="quiet">
              {detail}
            </Text>
          ) : null}
        </Stack>
        {short > 0 ? (
          <Text
            size="sm"
            tone="quiet"
          >{`${short} more ${short === 1 ? 'star' : 'stars'} to go`}</Text>
        ) : (
          <Button kind="family" onClick={onRedeem}>
            Get it
          </Button>
        )}
      </Stack>
    </Panel>
  );
}
