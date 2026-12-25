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
  How many more stars the bank needs for it, as the server says: zero when
  it can be bought now.
  */
  starsToGo: number;
  /**
  When it was last got and who chose: "Last got Friday, Jo chose".
  */
  lastGot?: string;
  /**
  The denser look for a tile short of room: title and cost, then the button or the stars to go.
  The detail and the last-got lines go.
  */
  isCompact?: boolean;
  onRedeem: () => void;
}

/**
One thing stars can buy. It has a button only when the bank holds enough;
otherwise it says how many more are needed, as the server counts them.
*/
export function RewardTile({
  title,
  detail,
  cost,
  starsToGo,
  lastGot,
  isCompact = false,
  onRedeem,
}: RewardTileProperties) {
  return (
    <Panel p={isCompact ? 'md' : 'lg'} h="100%">
      <Stack gap="sm" h="100%" justify="space-between">
        <Stack gap="xs">
          <Group justify="space-between" wrap="nowrap" align="flex-start">
            <Title order={4} isHeading={false}>
              {title}
            </Title>
            <Badge tone="family">{`${cost} ★`}</Badge>
          </Group>
          {detail && !isCompact ? (
            <Text size="sm" tone="quiet">
              {detail}
            </Text>
          ) : null}
          {lastGot && !isCompact ? <Text size="sm">{lastGot}</Text> : null}
        </Stack>
        {starsToGo > 0 ? (
          <Text
            size="sm"
            tone="quiet"
          >{`${String(starsToGo)} more ${starsToGo === 1 ? 'star' : 'stars'} to go`}</Text>
        ) : (
          <Button kind="family" onClick={onRedeem}>
            Get it
          </Button>
        )}
      </Stack>
    </Panel>
  );
}
