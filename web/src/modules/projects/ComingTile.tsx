import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { WidgetProperties } from '@/shared/board';
import {
  GuestsDialog,
  GuestsList,
  OffBoard,
  useProjects,
  useShouldShowParentButtons,
  WidgetTile,
} from '@/shared/board';
import { Dialog, fitToScreen, Notice, PersonAvatar, Text } from '@/shared/ds';
import type { ComingSettings } from './coming';

/**
The tile's main line: names as big as the tile's one line of words can be.
*/
const mainLine = { fontSize: fitToScreen(44, 0.5) };

/**
The most guests the tile names; the rest are "+N more".
*/
const MOST_NAMED = 3;

/**
Who is coming to a project: the guests as neutral initials and names, whole
rows or "+N more". A parent taps it for the Guests dialog; anyone else for the
whole list, read only.
*/
export function ComingTile({ settings }: WidgetProperties<ComingSettings>) {
  const projects = useProjects();
  const isParent = useShouldShowParentButtons();
  const [isOpen, setIsOpen] = useState(false);
  const project = projects.data?.find((each) => each.boardKey === settings.boardKey);
  const guests = project?.guests ?? [];
  const named = guests.slice(0, MOST_NAMED);
  return (
    <>
      <WidgetTile
        label="Coming"
        owner="family"
        isLight
        query={projects}
        {...((isParent || guests.length > named.length) && {
          onOpen: () => {
            setIsOpen(true);
          },
        })}
      >
        {() =>
          named.length === 0 ? (
            <Notice kind="empty" title="Nobody yet" />
          ) : (
            <Stack gap="xs" justify="center" flex={1}>
              <Group gap="md" wrap="wrap" align="center">
                {named.map((guest) => (
                  <Group key={guest.contactId} gap="xs" wrap="nowrap">
                    <PersonAvatar name={guest.name} size="xl" />
                    <Text kind="strong" style={mainLine}>
                      {guest.name}
                    </Text>
                  </Group>
                ))}
                {guests.length > named.length && (
                  <Text tone="quiet" style={mainLine}>
                    +{guests.length - named.length} more
                  </Text>
                )}
              </Group>
            </Stack>
          )
        }
      </WidgetTile>
      {project && (
        <OffBoard>
          {isParent ? (
            <GuestsDialog
              project={project}
              opened={isOpen}
              onClose={() => {
                setIsOpen(false);
              }}
            />
          ) : (
            <Dialog
              opened={isOpen}
              onClose={() => {
                setIsOpen(false);
              }}
              title="Coming"
            >
              <GuestsList guests={guests} />
            </Dialog>
          )}
        </OffBoard>
      )}
    </>
  );
}

/**
The gallery's picture of the tile: three neutral guests.
*/
export function ComingPreview() {
  return (
    <Group gap="md" p="md" wrap="nowrap">
      {['Ana', 'Ben', 'Cy'].map((name) => (
        <Group key={name} gap="xs" wrap="nowrap">
          <PersonAvatar name={name} size="xl" />
          <Text kind="strong" style={mainLine}>
            {name}
          </Text>
        </Group>
      ))}
    </Group>
  );
}
