import { NativeSelect, SegmentedControl, Stack, Switch } from '@mantine/core';
import { Text } from '../base/Text';
import type { TileSize } from '../layout/tileSize';
import { displayLabels } from './goalProgress';
import type { GoalDisplay } from './goalProgress';
import type { GoalLinkOption } from './goalTypes';

const sizes = [
  { value: '1x1', label: 'Small' },
  { value: '2x1', label: 'Wide' },
  { value: '1x2', label: 'Tall' },
  { value: '2x2', label: 'Large' },
] as const satisfies readonly { value: TileSize; label: string }[];

type GoalSize = TileSize;

/**
One change made on the settings of a goal.
*/
export interface GoalSettingsChange {
  size?: GoalSize;
  display?: GoalDisplay;
  isOnHome?: boolean;
  isParentsOnly?: boolean;
  /**
  The overarching goal it sits under. Empty for a goal that stands alone.
  */
  groupId?: string;
  /**
  What it follows for its number. Empty for a goal the family keeps up by hand.
  */
  linkId?: string;
}

interface GoalSettingsProperties {
  /**
  The goal's name, to label the controls.
  */
  title: string;
  /**
  The shape of the tile it is on. Leave out when it is on no tile, and the choice is hidden.
  */
  size?: GoalSize;
  display: GoalDisplay;
  /**
  The ways this goal can be drawn. One or none hides the choice.
  */
  displays: readonly GoalDisplay[];
  isOnHome: boolean;
  isParentsOnly: boolean;
  /**
  The overarching goals it could sit under. Leave out for a goal that is one itself.
  */
  groups?: readonly { id: string; title: string }[];
  groupId?: string;
  /**
  Things on the dashboard this type of goal can follow. None hides the choice.
  */
  links?: readonly GoalLinkOption[];
  linkId?: string;
  onChange: (change: GoalSettingsChange) => void;
}

/**
How one goal shows on the wall: how big, drawn as what, on the main page or
not, under which overarching goal, what it follows for its number, and whether it stays behind the parent
PIN. The same panel in a tile's settings and in the opened goal.
*/
export function GoalSettings({
  title,
  size,
  display,
  displays,
  isOnHome,
  isParentsOnly,
  groups,
  groupId = '',
  links = [],
  linkId = '',
  onChange,
}: GoalSettingsProperties) {
  return (
    <Stack gap="md">
      {size ? (
        <Stack gap="xs">
          <Text kind="strong">How big</Text>
          <SegmentedControl
            aria-label={`Size of ${title}`}
            data={[...sizes]}
            value={size}
            onChange={(value) => {
              const chosen = sizes.find((each) => each.value === value);
              if (chosen) onChange({ size: chosen.value });
            }}
          />
        </Stack>
      ) : null}
      {displays.length > 1 ? (
        <Stack gap="xs">
          <Text kind="strong">Show it as</Text>
          <SegmentedControl
            aria-label={`Show ${title} as`}
            data={displays.map((each) => ({ value: each, label: displayLabels[each] }))}
            value={display}
            onChange={(value) => {
              const chosen = displays.find((each) => each === value);
              if (chosen) onChange({ display: chosen });
            }}
          />
        </Stack>
      ) : null}
      <Switch
        label="Show on the main goals page"
        checked={isOnHome}
        onChange={(event) => {
          onChange({ isOnHome: event.currentTarget.checked });
        }}
      />
      {groups && groups.length > 0 ? (
        <NativeSelect
          label="Sits under"
          aria-label={`${title} sits under`}
          data={[
            { value: '', label: 'Nothing, it stands alone' },
            ...groups.map((group) => ({ value: group.id, label: group.title })),
          ]}
          value={groupId}
          onChange={(event) => {
            onChange({ groupId: event.currentTarget.value });
          }}
        />
      ) : null}
      {links.length > 0 ? (
        <NativeSelect
          label="Gets its number from"
          aria-label={`${title} gets its number from`}
          data={[
            { value: '', label: 'We keep it up ourselves' },
            ...links.map((link) => ({ value: link.id, label: `${link.name}, from ${link.place}` })),
          ]}
          value={linkId}
          onChange={(event) => {
            onChange({ linkId: event.currentTarget.value });
          }}
        />
      ) : null}
      <Switch
        label="Keep behind the parent PIN"
        description="Off the wall. Counted, never drawn."
        checked={isParentsOnly}
        onChange={(event) => {
          onChange({ isParentsOnly: event.currentTarget.checked });
        }}
      />
    </Stack>
  );
}
