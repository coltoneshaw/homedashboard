import type { ReactNode, SVGProps } from 'react';
import { pick } from '../internal/pick';
import classes from './EmptyArt.module.css';

/**
Which drawing. A drawing is added here when a screen needs one: `plate` is a
plate seen from above with a fork and a knife, `pot` a pot with its lid.
*/
type EmptyArtOf = 'plate' | 'pot';

interface EmptyArtProperties extends Omit<SVGProps<SVGSVGElement>, 'viewBox' | 'children'> {
  of: EmptyArtOf;
}

const drawings: Record<EmptyArtOf, ReactNode> = {
  plate: (
    <>
      <path
        fillRule="evenodd"
        className={pick(classes, 'rim')}
        d="M80 14a46 46 0 1 0 0.001 0zM80 28a32 32 0 1 1-0.001 0z"
      />
      <circle cx="80" cy="60" r="32" className={pick(classes, 'well')} />
      <path
        className={pick(classes, 'rim')}
        d="M20 22h3v14h2.5V22h3v14h2.5V22h3v18a6 6 0 0 1-5 5.9V94a2.5 2.5 0 0 1-5 0V45.9A6 6 0 0 1 20 40z"
      />
      <path
        className={pick(classes, 'rim')}
        d="M134 20c9 4 12 18 11 36h-5v38a2.5 2.5 0 0 1-5 0V20z"
      />
    </>
  ),
  pot: (
    <>
      <rect x="40" y="54" width="80" height="44" rx="10" className={pick(classes, 'rim')} />
      <rect x="30" y="64" width="12" height="7" rx="3.5" className={pick(classes, 'rim')} />
      <rect x="118" y="64" width="12" height="7" rx="3.5" className={pick(classes, 'rim')} />
      <path className={pick(classes, 'well')} d="M34 52a6 6 0 0 1 6-6h80a6 6 0 0 1 6 6z" />
      <rect x="74" y="36" width="12" height="8" rx="4" className={pick(classes, 'rim')} />
    </>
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
