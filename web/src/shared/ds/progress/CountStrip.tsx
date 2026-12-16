import { Box } from '@mantine/core';
import { Fragment } from 'react';
import { Figure } from '../base/Figure';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './CountStrip.module.css';

/**
What a count says, and so how its segment looks: the tones of `Badge`, with
the same meanings.
*/
type CountTone = 'strong' | 'plain' | 'family' | 'good' | 'attention' | 'urgent';

interface CountStripProperties {
  /**
  What is counted, for screen readers: "Jobs this week".
  */
  label: string;
  /**
  The counts in the order they are drawn, each with its tone and the word
  said after it: `{ tone: 'good', count: 5, label: 'done' }`.
  */
  counts: readonly { tone: CountTone; count: number; label: string }[];
}

/**
Several counts of one thing by how they stand, drawn as one strip: jobs done,
late and to do; meals planned and not. Each segment is as wide as its share,
and the words beside it read "5 done · 2 late · 3 to do". A count of zero is
left out. The digits are `Figure`s, so the strip hides its numbers with the
screen; the shares stay, since a share is not a figure.
*/
export function CountStrip({ label, counts }: CountStripProperties) {
  const isHidden = useIsNumbersHidden();
  const shown = counts.filter(({ count }) => count > 0);
  const said = shown.map(({ count, label: word }) =>
    isHidden ? word : `${String(count)} ${word}`,
  );
  const name = said.length === 0 ? label : `${label}: ${said.join(', ')}`;
  return (
    <Box className={pick(classes, 'root')} role="img" aria-label={name}>
      <Box className={pick(classes, 'strip')}>
        {shown.map(({ tone, count, label: word }) => (
          <Box
            key={word}
            className={pick(classes, 'segment')}
            data-tone={tone}
            __vars={{ '--count-share': String(count) }}
          />
        ))}
      </Box>
      {shown.length === 0 ? null : (
        <Text size="sm" className={pick(classes, 'words')}>
          {shown.map(({ count, label: word }, index) => (
            <Fragment key={word}>
              {index === 0 ? null : ' · '}
              <Figure value={String(count)} /> {word}
            </Fragment>
          ))}
        </Text>
      )}
    </Box>
  );
}
