import { Badge, Box, Button, Group, Popover, Stack, Text, VisuallyHidden } from '@mantine/core';
import { IconLayoutDashboard, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { pick } from '@/shared/ds';
import classes from './ArrangeButton.module.css';
import type { BoardLayout } from './boardStore';
import { ParentGate } from './ParentGate';
import { useRegistry } from './registry';
import { useSession } from './useSession';
import type { Widget } from './widget';

interface ArrangeButtonProperties {
  isArranging: boolean;
  onChange: (isArranging: boolean) => void;
  /**
  The board being arranged, so tiles can be added to it from here.
  */
  layout: BoardLayout;
  /**
  The person the board is for, when it is one person's.
  */
  personId?: number;
  /**
  The widgets a parent may add here, by id. Left out, every widget there is.
  */
  palette?: readonly string[];
  /**
  True for a board that is itself behind the parent PIN. Only such a board
  is offered the widgets that are for the parents alone.
  */
  isParentsBoard?: boolean;
}

/**
What one widget could still put on the board, as buttons.
*/
function Offers({ widget, layout }: { widget: Widget; layout: BoardLayout }) {
  const [first] = widget.sizes;
  return widget
    .useChoices()
    .filter((choice) => !layout.has(choice.id))
    .map((choice) => (
      <Button
        key={choice.id}
        variant="default"
        size="compact-sm"
        aria-label={`Put ${choice.label} on this page`}
        onClick={() => {
          layout.add({
            id: choice.id,
            widget: widget.id,
            size: choice.size ?? first,
            ...(choice.settings !== undefined && { settings: choice.settings }),
          });
        }}
      >
        {choice.label}
      </Button>
    ));
}

/**
Turns arranging on and off for the board on this screen. On an enrolled
wall it first asks for a parent's PIN. While arranging is on,
everything arranging needs beyond the tiles themselves is here in the
header, over the page and not in it, and no wider on a phone than the
button it replaces: what can be added, how to move things,
and whether the arrangement was saved. Nothing on the board moves to make room.
*/
export function ArrangeButton({
  isArranging,
  onChange,
  layout,
  personId,
  palette,
  isParentsBoard = false,
}: ArrangeButtonProperties) {
  const registry = useRegistry();
  const session = useSession();
  const [isAsking, setIsAsking] = useState(false);
  // An enrolled screen nobody has unlocked is the wall the children use. A
  // screen with no server, or one that was never enrolled, has nothing to
  // unlock: it arranges for itself, and the board says it was not saved.
  const isLocked = session.data?.authenticated === true && !session.data.canAdmin;
  const offered = registry.widgets.filter(
    (widget) =>
      (!palette || palette.includes(widget.id)) &&
      (!widget.isPersonal || personId !== undefined) &&
      (!widget.isParentsOnly || isParentsBoard),
  );
  return (
    <>
      {isArranging && layout.saveError !== undefined ? (
        <Badge color="coral" size="lg" role="alert">
          Only on this screen
          <VisuallyHidden>{`. It could not be saved for the others: ${layout.saveError}`}</VisuallyHidden>
        </Badge>
      ) : null}
      {isArranging ? (
        <Popover position="bottom-end" withArrow width={360}>
          <Popover.Target>
            <Button variant="default" aria-label="Add a tile">
              <IconPlus aria-hidden />
              <Box component="span" visibleFrom="sm" ml="xs">
                Add a tile
              </Box>
            </Button>
          </Popover.Target>
          <Popover.Dropdown>
            <Stack gap="sm">
              {layout.isFollowing ? (
                <Text size="sm">This page shows what it has; nothing can be added by hand.</Text>
              ) : (
                <Box className={pick(classes, 'offers')}>
                  <Text variant="label">Not on this page</Text>
                  <Group gap="xs" mt="xs">
                    {offered.map((widget) => (
                      <Offers key={widget.id} widget={widget} layout={layout} />
                    ))}
                  </Group>
                  <Text size="sm" className={pick(classes, 'none')}>
                    Everything is already on this page.
                  </Text>
                </Box>
              )}
              <Text size="sm" c="dimmed">
                Drag a tile to move it (with a finger, by its grip), drag its corner to resize it,
                or use the arrows on its handle.
              </Text>
            </Stack>
          </Popover.Dropdown>
        </Popover>
      ) : null}
      <Button
        variant={isArranging ? 'filled' : 'default'}
        aria-pressed={isArranging}
        aria-label={isArranging ? 'Done arranging' : 'Arrange'}
        leftSection={<IconLayoutDashboard aria-hidden />}
        onClick={() => {
          if (!isArranging && isLocked) setIsAsking(true);
          else onChange(!isArranging);
        }}
      >
        {isArranging ? 'Done' : 'Arrange'}
        {isArranging ? (
          <Box component="span" visibleFrom="sm">
            &nbsp;arranging
          </Box>
        ) : null}
      </Button>
      <ParentGate
        purpose="arrange this page"
        isOpen={isAsking}
        onClose={() => {
          setIsAsking(false);
        }}
        onUnlocked={() => {
          onChange(true);
        }}
      />
    </>
  );
}
