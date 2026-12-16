import { Stack } from '@mantine/core';
import { useState } from 'react';
import {
  BoardSheet,
  OffBoard,
  useAskWho,
  useFamily,
  useFrame,
  useOpenSheet,
  WidgetTile,
} from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Button, CountStrip, Figure, samplePeople, ScrollList, Text } from '@/shared/ds';
import {
  about,
  thingBoard,
  thingDefaults,
  thingGrid,
  thingKeeps,
  thingSuggests,
  thingTemplate,
  thingTemplateActions,
} from './playgroundBoard';

/*
The made-up widgets and the one sheet of the playground. Each shows a part
of the board or the design system working among the rest, with the made-up
family (Alex, Jo, Finn, Wren) and a made-up thing, "The camping trip".
*/

// The made-up family's faces, in the sample colours.
const [first, second, third, fourth] = samplePeople;
const faces = [
  { name: 'Alex', color: first.color },
  { name: 'Jo', color: second.color },
  { name: 'Finn', color: third.color },
  { name: 'Wren', color: fourth.color },
] as const;

const headings = ['Before', 'The car', 'The tent', 'The kitchen', 'Coming home'] as const;
const words = ['Friday', 'Saturday', 'Before we leave', 'Half done'] as const;

const groups = headings.map((heading, group) => ({
  heading,
  rows: Array.from({ length: 8 }, (_, index) => {
    const number = group * 8 + index + 1;
    return {
      id: `design.row.${String(number)}`,
      name: `Job ${String(number)}`,
      people: [faces[(group + index) % faces.length] ?? faces[0]],
      words: words[index % words.length] ?? '',
      ...(index === 2 && { badge: { tone: 'attention' as const, label: 'Late' } }),
      ...(index === 5 && { badge: { tone: 'good' as const, label: 'Done' } }),
    };
  }),
}));

/**
The thing's own tile, kept on its board: what it is, and the way to open it
as a board in a sheet.
*/
export function AboutTile() {
  const frame = useFrame();
  const { open } = useOpenSheet();
  const id = frame?.subject?.id ?? about.id;
  return (
    <WidgetTile
      label="The camping trip"
      emphasis="lead"
      onOpen={() => {
        open('design.thing', id);
      }}
    >
      <Text>Three nights by the lake in June. Everything on this board is for it.</Text>
    </WidgetTile>
  );
}

/**
Forty rows under five headings, more than a tile holds: the list scrolls
inside it and the board behind stays still.
*/
export function ListTile() {
  return (
    <WidgetTile label="Jobs for the trip">
      <ScrollList label="Everything to do" count={40} groups={groups} footer="That is all of it." />
    </WidgetTile>
  );
}

/**
Counts of one thing by how they stand, and figures in a sentence: all of
them hide with the eye.
*/
export function CountsTile() {
  return (
    <WidgetTile label="Packing">
      <Stack gap="xs">
        <CountStrip
          label="Things packed"
          counts={[
            { tone: 'good', count: 14, label: 'packed' },
            { tone: 'attention', count: 1, label: 'missing' },
            { tone: 'plain', count: 9, label: 'to pack' },
          ]}
        />
        <Text>
          Saved <Figure value="$240" /> of <Figure value="$400" />, for <Figure>3</Figure> nights.
        </Text>
      </Stack>
    </WidgetTile>
  );
}

/**
A tile that reads two modules: it is on a board only while Money is on.
*/
export function NeedsTile() {
  return (
    <WidgetTile label="Trip money">
      <Text>Only here while Money is on.</Text>
    </WidgetTile>
  );
}

/**
A button that is somebody's act: with nobody here it asks who it is first,
and then says whose tap it was.
*/
export function WhoTile() {
  const who = useAskWho('water the plants');
  const family = useFamily();
  const [doneBy, setDoneBy] = useState<number>();
  const name = family.people.find((person) => person.id === doneBy)?.name;
  return (
    <WidgetTile label="Before we go">
      <Stack gap="xs" align="flex-start">
        <Button
          kind="soft"
          onClick={() => {
            who.ask(setDoneBy);
          }}
        >
          Water the plants
        </Button>
        <Text tone="quiet">{name ? `${name} watered the plants` : 'Not watered yet'}</Text>
      </Stack>
      <OffBoard>{who.dialog}</OffBoard>
    </WidgetTile>
  );
}

/**
The made-up thing opened as a board in a sheet: the same board as the
playground's, arranged here as there.
*/
export function ThingSheet({ subject, onClose }: SheetProperties) {
  return (
    <BoardSheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title="The camping trip"
      aside="June"
      board={thingBoard(subject ?? '')}
      subject={{ kind: 'design.thing', id: subject ?? '' }}
      defaults={thingDefaults}
      keeps={thingKeeps}
      suggests={thingSuggests}
      startsFrom={thingTemplate}
      template={thingTemplateActions}
      grid={thingGrid}
    />
  );
}
