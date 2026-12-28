import { Group, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import { IconCheck, IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { PersonAvatar } from '../people/PersonAvatar';
import { pick } from '../internal/pick';
import { clockWords, prepWords } from './clockWords';
import classes from './DinnerMarks.module.css';

/**
Something to do before dinner. `atTime` is HH:MM: "Start" at 09:00 reads
"Start by 9:00 AM".
*/
interface PrepStep {
  note: string;
  /**
  HH:MM, the time it has to be done by.
  */
  atTime?: string;
  isDone: boolean;
  /**
  This reader may not tick it: it is drawn as words, with no tap.
  */
  isLocked?: boolean;
}

interface DinnerMarksProperties {
  /**
  Who cooks: their name and face. Leave out when nobody is set, and the row starts at the time.
  */
  cook?: { name: string; color: string };
  /**
  When dinner is served, HH:MM.
  */
  serveTime?: string;
  prep?: readonly PrepStep[];
  /**
  What is still to buy: "Buy buns" for one thing (name it), "Buy 3" for more.
  */
  toBuy?: { count: number; firstName?: string };
  /**
  Ticks a prep step off. Without it the steps are only words.
  */
  onPrepToggle?: (index: number, isDone: boolean) => void;
  /**
  One mark to a row, the last at the bottom: a day card stacks its notes over its Change line.
  */
  isStacked?: boolean;
  /**
  Always one line: when it cannot fit, "Jo cooks" is drawn "Jo" (the word is still read).
  */
  isOneLine?: boolean;
}

/**
Whether the row is too wide for its box on one line. Its natural width is read
while it is whole (again when its words change), so it comes back whole once
there is room again.
*/
function useTooWide(isOn: boolean, words: string) {
  const row = useRef<HTMLDivElement | null>(null);
  const [room, setRoom] = useState(0);
  const [whole, setWhole] = useState(0);
  const isTooWide = isOn && room > 0 && whole > room;
  useLayoutEffect(() => {
    const box = row.current?.parentElement;
    if (!isOn || !box) return undefined;
    setRoom(box.clientWidth);
    if (typeof ResizeObserver === 'undefined') return undefined;
    const observer = new ResizeObserver(() => {
      setRoom(box.clientWidth);
    });
    observer.observe(box);
    return () => {
      observer.disconnect();
    };
  }, [isOn]);
  useLayoutEffect(() => {
    if (isOn && !isTooWide && row.current) setWhole(row.current.scrollWidth);
  }, [isOn, isTooWide, room, words]);
  return { row, isTooWide };
}

function buyWords({ count, firstName }: { count: number; firstName?: string }): string {
  return count === 1 && firstName ? `Buy ${firstName}` : `Buy ${count}`;
}

/**
The marks under a dinner, as words in one size on one baseline: who cooks,
then the time, then what is to be done, which is in the attention tone.
Dinner tonight and every day's card on Meals share it.
*/
export function DinnerMarks({
  cook,
  serveTime,
  prep = [],
  toBuy,
  onPrepToggle,
  isStacked = false,
  isOneLine = false,
}: DinnerMarksProperties) {
  const { row, isTooWide } = useTooWide(isOneLine, `${cook?.name ?? ''} ${serveTime ?? ''}`);
  return (
    <Group
      ref={row}
      gap="xs"
      align={isStacked ? 'flex-start' : 'baseline'}
      className={pick(classes, 'marks')}
      {...(isStacked && { 'data-stacked': true })}
      {...(isOneLine && { wrap: 'nowrap', 'data-one-line': true })}
    >
      {cook ? (
        <Group gap="xs" wrap="nowrap" align="center">
          <PersonAvatar name={cook.name} color={cook.color} size="sm" />
          <Text size="sm" kind="strong">
            {cook.name}
            {isTooWide ? <VisuallyHidden> cooks</VisuallyHidden> : ' cooks'}
          </Text>
        </Group>
      ) : null}
      {serveTime ? (
        <Text size="sm" tone="quiet">
          {clockWords(serveTime)}
        </Text>
      ) : null}
      {prep.map((step, index) => {
        const words = prepWords(step);
        if (step.isLocked) {
          return (
            <Group key={index} gap="xs" wrap="nowrap" align="center">
              {step.isDone ? <Icon of={IconCheck} size="sm" tone="quiet" label="Done" /> : null}
              <Icon of={IconLock} size="sm" tone="quiet" label="Locked" />
              <Text size="sm" tone="quiet" className={step.isDone ? pick(classes, 'done') : ''}>
                {words}
              </Text>
            </Group>
          );
        }
        const tone = step.isDone ? 'quiet' : 'attention';
        if (!onPrepToggle) {
          return (
            <Text key={index} size="sm" tone={tone}>
              {words}
            </Text>
          );
        }
        return (
          <UnstyledButton
            key={index}
            role="checkbox"
            aria-checked={step.isDone}
            className={pick(classes, isStacked ? 'stackedStep' : 'step')}
            onClick={() => {
              onPrepToggle(index, !step.isDone);
            }}
          >
            <Text
              size="sm"
              tone={tone}
              component="span"
              className={step.isDone ? pick(classes, 'done') : ''}
            >
              {words}
            </Text>
          </UnstyledButton>
        );
      })}
      {toBuy && toBuy.count > 0 ? (
        <Text size="sm" tone="attention">
          {buyWords(toBuy)}
        </Text>
      ) : null}
    </Group>
  );
}
