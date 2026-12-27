import { UnstyledButton } from '@mantine/core';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { moreWords } from './moreWords';
import classes from './MoreLine.module.css';

interface MoreLineProperties {
  /**
  How many were left out.
  */
  count: number;
  /**
  Opens what holds the rest; the line is then a button.
  */
  onOpen?: () => void;
  /**
  What the rows are, in the plural: "rewards". With it the button says what
  it opens ("Show all 6 rewards"), and a line standing for every row reads
  "6 rewards" rather than "+6 more".
  */
  noun?: string;
  /**
  The noun for one, with `noun`: "dinner" beside "dinners". Left out, a list of
  one reads "1 dinners", so give it wherever a list can hold a single row.
  */
  singular?: string;
  /**
  The words the line always uses where the column is narrow, for one and for many: "event" and
  "events" for the noun "events on Mon 14". They replace `noun` and `singular` on the line; the
  button still names all of it.
  */
  short?: { one: string; many: string };
  /**
  How many there are in all, with `noun`.
  */
  total?: number;
}

/**
The last place in a list that did not all fit: how many were left out.
It is always drawn when something is left out; with `onOpen` it is a button
to what holds the rest, as tall as a finger needs when it has a `noun`.
*/
export function MoreLine({
  count,
  onOpen,
  noun,
  singular,
  short,
  total: all = count,
}: MoreLineProperties) {
  const named = all === 1 && singular ? singular : noun;
  const said = short ? (all === 1 ? short.one : short.many) : (named ?? noun);
  const words = noun && count >= all ? `${String(all)} ${said ?? noun}` : moreWords(count).shown;
  const line = (
    <Panel kind="lane" radius="sm" px="sm" py="calc(var(--mantine-spacing-xs) / 4)">
      <Text size="sm" tone="quiet">
        {words}
      </Text>
    </Panel>
  );
  return onOpen ? (
    <UnstyledButton
      data-more
      onClick={onOpen}
      // A list that says what it holds (FitList) draws its line after its rows, where it has a
      // finger's height; a list that keeps the line inside its own rows keeps it one line tall.
      {...(noun
        ? {
            className: pick(classes, 'button'),
            'aria-label': `Show all ${String(all)} ${named ?? noun}`,
          }
        : {})}
    >
      {line}
    </UnstyledButton>
  ) : (
    <div data-more>{line}</div>
  );
}
