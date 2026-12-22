import { Stack } from '@mantine/core';
import { useFollowed, useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  BigNumber,
  Countdown,
  goalPercent,
  goalStanding,
  GoalStatus,
  Notice,
  Ring,
  Text,
  tileSpan,
  Title,
} from '@/shared/ds';
import type { GoalProgress } from '@/shared/ds';
import { daysBetween, isDay, longDay } from '@/lib/dates';

/**
What a parent writes on a note, and how loud the tile is.
*/
export interface NoteSettings {
  title: string;
  words: string;
  look: 'normal' | 'lead' | 'quiet';
}

// How many lines of a note fit in a tile one row tall; each row more fits as many again.
const LINES_A_ROW = 3;

/**
A note: a title and whatever a parent wrote under it.
*/
export function NoteTile({ settings, size }: WidgetProperties<NoteSettings>) {
  const lines = settings.words.split('\n').filter((line) => line.trim() !== '');
  return (
    <WidgetTile label={settings.title} emphasis={settings.look}>
      {lines.length === 0 ? (
        <Text tone="quiet">Nothing written yet. Arrange this page to write it.</Text>
      ) : (
        <Stack gap="xs">
          {lines.slice(0, tileSpan(size).rows * LINES_A_ROW).map((line, index) => (
            // A note's lines have no ids, and never reorder while it is shown.
            <Text key={index} size="lg" lineClamp={2}>
              {line}
            </Text>
          ))}
        </Stack>
      )}
    </WidgetTile>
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
export function CountdownTile({ settings }: WidgetProperties<CountdownSettings>) {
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
        <Countdown
          count={left}
          unit={left === 1 ? 'sleep' : 'sleeps'}
          until={`until ${settings.title}`}
        />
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
A linked number as a figure to read from across the room and the words
under it. A count shows the count; anything else shows how far along it is.
*/
function figureOf(progress: GoalProgress): { big: string; small: string } {
  return progress.kind === 'number' && !progress.isPercentOnly
    ? { big: String(progress.value), small: `of ${progress.target} ${progress.unit}` }
    : { big: `${goalPercent(progress) ?? 0}%`, small: goalStanding(progress) };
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
export function NumberTile({ settings }: WidgetProperties<NumberSettings>) {
  const followed = useFollowed(settings.follow);
  const title = settings.title.trim();
  const metric = followed.state === 'ready' ? followed.metric : undefined;
  return (
    <WidgetTile
      label={title || (metric?.name ?? 'Number')}
      {...(metric && { hint: metric.place, status: <GoalStatus status={metric.status} /> })}
      followed={followed}
      ifUnlinked={<BigNumber big={String(settings.value)} small={settings.caption} />}
    >
      {(read) => <BigNumber {...figureOf(read.progress)} />}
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
export function ProgressTile({ settings }: WidgetProperties<ProgressSettings>) {
  const { done, of, drawing } = settings;
  const followed = useFollowed(settings.follow);
  const metric = followed.state === 'ready' ? followed.metric : undefined;
  const title = settings.title.trim() || (metric?.name ?? 'Progress');
  const draw = (percent: number, standing: string, isLinked: boolean) =>
    drawing === 'ring' ? (
      <Stack gap="xs">
        <Ring value={percent} label={title} />
        {isLinked ? <Text tone="quiet">{standing}</Text> : null}
      </Stack>
    ) : (
      <BigNumber big={`${percent}%`} small={standing} />
    );
  const handStanding = `${done} of ${of}`;
  const hint = metric?.place ?? (followed.state === 'unlinked' ? handStanding : '');
  return (
    <WidgetTile
      label={title}
      hint={hint}
      {...(metric && { status: <GoalStatus status={metric.status} /> })}
      followed={followed}
      ifUnlinked={draw(Math.round((Math.min(done, of) / of) * 100), handStanding, false)}
    >
      {(read) => draw(goalPercent(read.progress) ?? 0, goalStanding(read.progress), true)}
    </WidgetTile>
  );
}
