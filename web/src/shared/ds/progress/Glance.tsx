import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { Figure } from '../base/Figure';
import { pick } from '../internal/pick';
import { FitText } from '../layout/FitText';
import classes from './Glance.module.css';
import { Ring } from './Ring';

/**
What a tile that holds one thing draws with its room: the thing grows until
it fills the tile, and its words grow with it. `isWide` is a tile at least
four columns across: the words go beside the thing, not under it.
*/
interface GlanceFrame {
  isWide: boolean;
  /**
  Along the foot, the full width: `Segments size="xl"`.
  */
  foot?: ReactNode;
}

function Frame({
  isWide,
  top,
  foot,
  children,
}: GlanceFrame & { top?: ReactNode; children: ReactNode }) {
  return (
    <Box className={pick(classes, 'glance')} data-wide={isWide || undefined}>
      {top}
      <Box className={pick(classes, 'middle')}>{children}</Box>
      {foot === undefined ? null : <Box className={pick(classes, 'foot')}>{foot}</Box>}
    </Box>
  );
}

/**
A tile of written lines, each as large as all of them can be.
*/
export function GlanceLines({ lines, label }: { lines: readonly string[]; label: string }) {
  return (
    <Box className={pick(classes, 'glance')}>
      <FitText largest={90} signature={lines.join('\n')}>
        <Box component="ul" aria-label={label} className={pick(classes, 'lines')}>
          {lines.map((line, index) => (
            <Box key={index} component="li" className={pick(classes, 'line')}>
              {line}
            </Box>
          ))}
        </Box>
      </FitText>
    </Box>
  );
}

interface GlanceNumberProperties extends GlanceFrame {
  value: string;
  /**
  What the number counts, as a heading beside it: "sleeps".
  */
  unit?: string;
  /**
  What it is about. Under the unit and quieter when there is one, else
  in its place.
  */
  words?: string;
  /**
  A heading over the number: what it is, or the day it counts to.
  */
  top?: string;
  /**
  Which side the heading sits on.
  */
  topAlign?: 'start' | 'end';
}

/**
A number as large as the tile allows, with its words beside it on a wide
tile and under it on a narrow one.
*/
export function GlanceNumber({
  value,
  unit,
  words,
  top,
  topAlign = 'start',
  isWide,
  foot,
}: GlanceNumberProperties) {
  const heading =
    top === undefined || top === '' ? undefined : (
      <Box className={pick(classes, 'top')} data-align={topAlign}>
        {top}
      </Box>
    );
  return (
    <Frame isWide={isWide} top={heading} foot={foot}>
      <FitText signature={[value, unit, words, String(isWide)].join('|')}>
        <Box className={pick(classes, 'pair')}>
          <Box className={pick(classes, 'number')}>
            <Figure value={value} />
          </Box>
          {unit === undefined && (words === undefined || words === '') ? null : (
            <Box
              className={pick(classes, 'side')}
              data-has-unit={unit === undefined ? undefined : true}
            >
              {unit === undefined ? null : <Box className={pick(classes, 'unit')}>{unit}</Box>}
              {words === undefined || words === '' ? null : (
                <Box className={pick(classes, 'words')}>{words}</Box>
              )}
            </Box>
          )}
        </Box>
      </FitText>
    </Frame>
  );
}

interface GlanceRingProperties extends GlanceFrame {
  /**
  0 to 100.
  */
  value: number;
  /**
  What the ring is of, for a screen reader.
  */
  label: string;
  /**
  Where it stands in words: "6 of 10".
  */
  standing: string;
}

/**
A ring as large as the tile allows, with where it stands beside it on a
wide tile and under it on a narrow one.
*/
export function GlanceRing({ value, label, standing, isWide, foot }: GlanceRingProperties) {
  return (
    <Frame isWide={isWide} foot={foot}>
      <Box className={pick(classes, 'ringRow')}>
        <Box className={pick(classes, 'ring')}>
          <Ring value={value} label={label} />
        </Box>
        <Box className={pick(classes, 'standing')}>
          <FitText largest={160} signature={`${standing}|${String(isWide)}`}>
            <Box className={pick(classes, 'standingWords')}>
              <Figure value={standing} />
            </Box>
          </FitText>
        </Box>
      </Box>
    </Frame>
  );
}
