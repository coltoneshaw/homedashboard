import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { OffBoard, useFollowed, useNow, WidgetTile } from '@/shared/board';
import type { MetricReading, WidgetProperties } from '@/shared/board';
import {
  Badge,
  BigNumber,
  Countdown,
  Dialog,
  Filling,
  FitList,
  Notice,
  Ring,
  Text,
  tileSpan,
  Title,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { daysBetween, isDay, longDay } from '@/lib/dates';

/**
What a parent writes on a note, and how loud the tile is.
*/
export interface NoteSettings {
  title: string;
  words: string;
  look: 'normal' | 'lead' | 'quiet';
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
  return (
    <>
      <WidgetTile
        label={settings.title}
        emphasis={settings.look}
        {...(lines.length > 0 && {
          onOpen: () => {
            setIsOpen(true);
          },
        })}
      >
        {lines.length === 0 ? (
          <Notice kind="empty" title="Nothing written yet" detail="Arrange this page to write it" />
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
  return (
    <WidgetTile label="Countdown" hint={longDay(settings.day)}>
      {left > 0 ? (
        <Grow size={size}>
          <Countdown
            count={left}
            unit={left === 1 ? 'sleep' : 'sleeps'}
            until={`until ${settings.title}`}
          />
        </Grow>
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
  The id of the number it is linked to, or '' when it is typed in.
  */
  follow: string;
  value: number;
  caption: string;
}

/**
A number to read from across the room. Linked, it shows that number, how
it is going, and where it comes from.
*/
export function NumberTile({ settings, size }: WidgetProperties<NumberSettings>) {
  const followed = useFollowed(settings.follow);
  const title = settings.title.trim();
  const metric = followed.state === 'ready' ? followed.metric : undefined;
  return (
    <WidgetTile
      label={title || (metric?.name ?? 'Number')}
      {...(metric && { hint: metric.group, ...statusOf(metric.reading) })}
      followed={followed}
      ifUnlinked={
        <Grow size={size}>
          <BigNumber big={String(settings.value)} small={settings.caption} />
        </Grow>
      }
    >
      {({ reading }) => (
        <Grow size={size}>
          <BigNumber big={reading.big} small={reading.small} />
        </Grow>
      )}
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
  The id of the number it is linked to, or '' when it is typed in.
  */
  follow: string;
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
  const metric = followed.state === 'ready' ? followed.metric : undefined;
  const title = settings.title.trim() || (metric?.name ?? 'Progress');
  const draw = (percent: number, standing: string, isLinked: boolean) =>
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
  const handStanding = `${done} of ${of}`;
  const hint = metric?.group ?? (followed.state === 'unlinked' ? handStanding : '');
  return (
    <WidgetTile
      label={title}
      hint={hint}
      {...(metric && statusOf(metric.reading))}
      followed={followed}
      ifUnlinked={draw(Math.round((Math.min(done, of) / of) * 100), handStanding, false)}
    >
      {({ reading }) => draw(reading.percent, `${reading.big} ${reading.small}`, true)}
    </WidgetTile>
  );
}
