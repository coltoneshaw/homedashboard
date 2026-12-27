import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import {
  followedMetric,
  OffBoard,
  useFamily,
  useIsPhone,
  useFollowed,
  useNow,
  WidgetTile,
} from '@/shared/board';
import type { MetricReading, WidgetProperties } from '@/shared/board';
import {
  Badge,
  BigNumber,
  Countdown,
  Dialog,
  Filling,
  FitList,
  GlanceLines,
  GlanceNumber,
  GlanceRing,
  Notice,
  Ring,
  Segments,
  Text,
  tileSpan,
  Title,
  writeNumber,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { daysBetween, isDay, longDay } from '@/lib/dates';
import type { OutputAsk } from '@/lib/wire';

/**
What a parent writes on a note, and how loud the tile is.
*/
export interface NoteSettings {
  title: string;
  words: string;
  emphasis: 'normal' | 'lead' | 'quiet';
}

/**
From two rows up the tile holds one thing as large as it can be.
*/
function isTall(size: TileSize) {
  return tileSpan(size).rows > 1;
}

/**
At four columns and wider the words go beside the thing.
*/
function isWide(size: TileSize) {
  return tileSpan(size).cols >= 4;
}

/**
From two rows up a drawing grows with its tile; one row keeps it at its own size.
*/
function Grow({ size, children }: { size: TileSize; children: ReactNode }) {
  return tileSpan(size).rows > 1 ? <Filling steps="large">{children}</Filling> : children;
}

/**
A note: a title and whatever a parent wrote under it. Lines the tile has no
room for end in "+N more", and a tap opens the whole note.
*/
export function NoteTile({ settings, size }: WidgetProperties<NoteSettings>) {
  const [isOpen, setIsOpen] = useState(false);
  const lines = settings.words.split('\n').filter((line) => line.trim() !== '');
  const rows = lines.map((line, index) => ({ key: String(index), line }));
  const written = isTall(size) ? (
    <GlanceLines lines={lines} label={settings.title} />
  ) : (
    <Grow size={size}>
      <FitList
        label={settings.title}
        noun="lines"
        singular="line"
        items={rows}
        keyOf={(row) => row.key}
        onMore={() => {
          setIsOpen(true);
        }}
      >
        {(row) => (
          <Text size="lg" lineClamp={2} data-grows="detail">
            {row.line}
          </Text>
        )}
      </FitList>
    </Grow>
  );
  return (
    <>
      <WidgetTile
        label={settings.title}
        emphasis={settings.emphasis}
        {...(lines.length > 0 && {
          onOpen: () => {
            setIsOpen(true);
          },
        })}
      >
        {lines.length === 0 ? (
          <Notice kind="empty" title="Nothing written yet" detail="Arrange this page to write it" />
        ) : (
          written
        )}
      </WidgetTile>
      <OffBoard>
        <Dialog
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
          title={settings.title}
        >
          <Stack gap="xs">
            {lines.map((line, index) => (
              <Text key={index} size="lg">
                {line}
              </Text>
            ))}
          </Stack>
        </Dialog>
      </OffBoard>
    </>
  );
}

/**
What a countdown counts to.
*/
export interface CountdownSettings {
  title: string;
  day: string;
}

/**
How many sleeps until a day a parent picked.
*/
export function CountdownTile({ settings, size }: WidgetProperties<CountdownSettings>) {
  const { today } = useNow();
  if (!isDay(settings.day)) {
    return (
      <WidgetTile label="Countdown">
        <Notice
          kind="empty"
          title="No day picked yet"
          detail="Arrange this page to say what it counts down to."
        />
      </WidgetTile>
    );
  }
  const left = daysBetween(today, settings.day);
  const counting = isTall(size) ? (
    <GlanceNumber
      top={longDay(settings.day)}
      topAlign="end"
      value={String(left)}
      unit={left === 1 ? 'sleep' : 'sleeps'}
      words={`until ${settings.title}`}
      isWide={isWide(size)}
      foot={
        <Segments
          total={Math.min(Math.ceil(left / 7), 30)}
          filled={Math.min(Math.ceil(left / 7), 30)}
          label="Weeks to go"
          size="xl"
        />
      }
    />
  ) : (
    <Grow size={size}>
      <Countdown
        count={left}
        unit={left === 1 ? 'sleep' : 'sleeps'}
        until={`until ${settings.title}`}
      />
    </Grow>
  );
  return (
    <WidgetTile label="Countdown" hint={longDay(settings.day)}>
      {left > 0 ? (
        counting
      ) : (
        <Stack gap={0}>
          <Title order={2}>{left === 0 ? 'Today' : 'Done'}</Title>
          <Text tone="quiet">
            {left === 0 ? settings.title : `${settings.title} was ${longDay(settings.day)}`}
          </Text>
        </Stack>
      )}
    </WidgetTile>
  );
}

/**
How a linked number is going, as its module said it, for the corner of its tile.
*/
function statusOf(reading: MetricReading) {
  return reading.status
    ? { status: <Badge tone={reading.status.tone}>{reading.status.label}</Badge> }
    : {};
}

/**
One number, typed in or linked to one another module keeps.
*/
export interface NumberSettings {
  /**
  Left empty, a linked tile is named after what it is linked to.
  */
  title: string;
  /**
  What it is linked to: the id of a module's number, the output it asks
  for, or '' when it is typed in.
  */
  follow: string | OutputAsk;
  value: number;
  caption: string;
}

const SPAN_WORDS: Readonly<Record<NonNullable<OutputAsk['window']>, string>> = {
  today: 'today',
  week: 'this week',
  month: 'this month',
  year: 'this year',
};

/**
A number to read from across the room. Linked, it shows that number, how
it is going, and where it comes from.
*/
export function NumberTile({ settings, size }: WidgetProperties<NumberSettings>) {
  const followed = useFollowed(settings.follow);
  const title = settings.title.trim();
  const metric = followedMetric(followed);
  const name = title || (metric?.name ?? 'Number');
  // Linked to one person's number, the tile is theirs, like their other tiles.
  const ask = typeof settings.follow === 'string' ? undefined : settings.follow;
  const personId = ask?.personId;
  // Over what the number is counted, said under it; a number with no span says nothing more.
  const span = ask?.window === undefined ? undefined : SPAN_WORDS[ask.window];
  const who = useFamily().people.find((person) => person.id === personId);
  const whose = who
    ? { hint: who.name, owner: { color: who.color } }
    : metric?.group && { hint: metric.group };
  // A phone stacks tiles in one column and draws each one tall, so the number fills it there too.
  const isPhone = useIsPhone();
  const show = (big: string, small: string) =>
    isPhone || isTall(size) ? (
      <GlanceNumber
        {...(isTall(size) && { top: name })}
        value={big}
        words={small}
        isWide={isWide(size)}
      />
    ) : (
      <Grow size={size}>
        <BigNumber big={big} small={small} />
      </Grow>
    );
  return (
    <WidgetTile
      label={name}
      {...whose}
      {...(followed.state === 'ready' && statusOf(followed.metric.reading))}
      followed={followed}
      ifUnlinked={show(String(settings.value), settings.caption)}
    >
      {({ reading }) => {
        const { big, small } = writeNumber(reading);
        return show(big, span ? `${small} ${span}`.trim() : small);
      }}
    </WidgetTile>
  );
}

/**
How far along something is, typed in or linked to a number another module keeps.
*/
export interface ProgressSettings {
  /**
  Left empty, a linked tile is named after what it is linked to.
  */
  title: string;
  /**
  The number it is linked to, or '' when it is typed in.
  */
  follow: string | OutputAsk;
  done: number;
  of: number;
  drawing: 'ring' | 'number';
}

/**
How far along something is, as a ring or as the number itself. Linked, it
says how that is going and where it comes from.
*/
export function ProgressTile({ settings, size }: WidgetProperties<ProgressSettings>) {
  const { done, of, drawing } = settings;
  const followed = useFollowed(settings.follow);
  const metric = followedMetric(followed);
  const title = settings.title.trim() || (metric?.name ?? 'Progress');
  // A box for each one counts at a glance up to thirty; past that the ring says it.
  const foot =
    of > 0 && of <= 30 ? (
      <Segments total={of} filled={Math.min(done, of)} label={title} size="xl" />
    ) : undefined;
  const tall = (percent: number, standing: string, isLinked: boolean) =>
    drawing === 'ring' ? (
      <GlanceRing
        value={percent}
        label={title}
        standing={standing}
        isWide={isWide(size)}
        {...(!isLinked && foot && { foot })}
      />
    ) : (
      <GlanceNumber
        value={`${percent}%`}
        words={standing}
        isWide={isWide(size)}
        {...(!isLinked && foot && { foot })}
      />
    );
  const flat = (percent: number, standing: string, isLinked: boolean) =>
    drawing === 'ring' ? (
      <Stack gap="xs" flex={1} mih={0}>
        <Grow size={size}>
          <Ring value={percent} label={title} />
        </Grow>
        {isLinked ? <Text tone="quiet">{standing}</Text> : null}
      </Stack>
    ) : (
      <Grow size={size}>
        <BigNumber big={`${percent}%`} small={standing} />
      </Grow>
    );
  const draw = (percent: number, standing: string, isLinked: boolean) =>
    isTall(size) ? tall(percent, standing, isLinked) : flat(percent, standing, isLinked);
  const handStanding = `${done} of ${of}`;
  const hint = metric?.group ?? (followed.state === 'unlinked' ? handStanding : '');
  return (
    <WidgetTile
      label={title}
      hint={hint}
      {...(followed.state === 'ready' && statusOf(followed.metric.reading))}
      followed={followed}
      ifUnlinked={draw(Math.round((Math.min(done, of) / of) * 100), handStanding, false)}
    >
      {({ reading }) => {
        const { big, small } = writeNumber(reading);
        return draw(reading.percent, `${big} ${small}`, true);
      }}
    </WidgetTile>
  );
}
