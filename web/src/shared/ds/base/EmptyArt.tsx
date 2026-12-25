import type { ReactNode, SVGProps } from 'react';
import { pick } from '../internal/pick';
import classes from './EmptyArt.module.css';

/**
Which drawing. A drawing is added here when a screen needs one. `cloche` is a
dome lid lifted a little off its plate, with a question mark of steam curling
from under it: "what's for dinner?".
*/
type EmptyArtOf = 'cloche';

interface EmptyArtProperties extends Omit<SVGProps<SVGSVGElement>, 'viewBox' | 'children'> {
  of: EmptyArtOf;
}

const drawings: Record<EmptyArtOf, ReactNode> = {
  cloche: (
    <g className={pick(classes, 'rim')}>
      <rect x="22" y="104" width="116" height="11" rx="5.5" />
      <g transform="translate(-4 -26) rotate(-8 80 86)">
        <path d="M30 86A50 50 0 0 1 130 86a4 4 0 0 1-4 4H34a4 4 0 0 1-4-4z" />
        <circle cx="80" cy="33" r="7.5" />
      </g>
      <path className={pick(classes, 'curl')} d="M68 78c0-9 6-13 13-13s13 5 13 10c0 8-10 8-10 15" />
      <circle cx="84" cy="97" r="4" />
    </g>
  ),
};

/**
A quiet drawing that says "nothing here" where a picture would be: a shadow
of the thing, one flat tone a step off whatever it sits on (a tint of the
surrounding text color, so it is a shadow on white, yellow or dark), no
outline. It is decoration: a screen reader skips it, the words beside it say it.
*/
export function EmptyArt({ of, className, ...rest }: EmptyArtProperties) {
  return (
    <svg
      viewBox="0 0 160 120"
      aria-hidden="true"
      focusable="false"
      className={[pick(classes, 'art'), className].filter(Boolean).join(' ')}
      {...rest}
    >
      {drawings[of]}
    </svg>
  );
}
