import type { ReactNode, SVGProps } from 'react';
import { pick } from '../internal/pick';
import classes from './EmptyArt.module.css';

/**
Which drawing. A drawing is added here when a screen needs one. `plate` is a
plate seen from above with a fork and a knife; `wobble` the same drawn by hand
with crumbs; `face` a plate that smiles; `cloche` a lifted dome lid with a
question mark of steam.
*/
type EmptyArtOf = 'plate' | 'wobble' | 'face' | 'cloche';

interface EmptyArtProperties extends Omit<SVGProps<SVGSVGElement>, 'viewBox' | 'children'> {
  of: EmptyArtOf;
}

const ring = 'M80 14a46 46 0 1 0 0.001 0zM80 28a32 32 0 1 1-0.001 0z';

function Fork({ at }: { at: string }) {
  return (
    <g transform={at}>
      <rect x="-9" y="-36" width="5" height="24" rx="2.5" />
      <rect x="-2.5" y="-36" width="5" height="24" rx="2.5" />
      <rect x="4" y="-36" width="5" height="24" rx="2.5" />
      <path d="M-9 -16h18v8a9 9 0 0 1-18 0z" />
      <rect x="-3" y="-4" width="6" height="46" rx="3" />
    </g>
  );
}

function Knife({ at }: { at: string }) {
  return (
    <g transform={at}>
      <path d="M-3 -38c11 3 13 20 12 36a4 4 0 0 1-4 4h-8z" />
      <rect x="-3" y="0" width="7" height="42" rx="3.5" />
    </g>
  );
}

const wobbleWell =
  'M80 32C98 31 112 44 110 61C108 79 94 92 77 90C58 88 49 75 51 58C53 42 65 33 80 32Z';

const drawings: Record<EmptyArtOf, ReactNode> = {
  plate: (
    <>
      <g className={pick(classes, 'rim')}>
        <path fillRule="evenodd" d={ring} />
        <path d="M20 22h3v14h2.5V22h3v14h2.5V22h3v18a6 6 0 0 1-5 5.9V94a2.5 2.5 0 0 1-5 0V45.9A6 6 0 0 1 20 40z" />
        <path d="M134 20c9 4 12 18 11 36h-5v38a2.5 2.5 0 0 1-5 0V20z" />
      </g>
      <circle cx="80" cy="60" r="32" className={pick(classes, 'well')} />
    </>
  ),
  wobble: (
    <>
      <g className={pick(classes, 'rim')}>
        <path
          fillRule="evenodd"
          d={`M82 15C108 13 128 33 126 60C124 90 102 108 76 106C48 104 30 84 33 56C36 32 56 17 82 15Z${wobbleWell}`}
        />
        <Fork at="translate(22 62) rotate(-16)" />
        <Knife at="translate(139 60) rotate(13)" />
        <circle cx="52" cy="112" r="3.5" />
        <circle cx="64" cy="109" r="2.5" />
        <circle cx="108" cy="112" r="3" />
        <circle cx="122" cy="108" r="2" />
      </g>
      <path d={wobbleWell} className={pick(classes, 'well')} />
    </>
  ),
  face: (
    <>
      <g className={pick(classes, 'rim')}>
        <path fillRule="evenodd" d={ring} />
        <circle cx="67" cy="52" r="6" />
        <circle cx="93" cy="52" r="6" />
        <path d="M62 68C70 84 90 84 98 68C94 76 66 76 62 68z" />
        <Fork at="translate(24 84) rotate(-38)" />
        <Knife at="translate(136 84) rotate(38)" />
      </g>
      <circle cx="80" cy="60" r="32" className={pick(classes, 'well')} />
    </>
  ),
  cloche: (
    <g className={pick(classes, 'rim')}>
      <rect x="22" y="104" width="116" height="11" rx="5.5" />
      <g transform="translate(-4 -26) rotate(-8 80 86)">
        <path d="M30 86A50 50 0 0 1 130 86a4 4 0 0 1-4 4H34a4 4 0 0 1-4-4z" />
        <circle cx="80" cy="33" r="7.5" />
      </g>
      <path
        className={pick(classes, 'curl')}
        d="M68 78c0-9 6-13 13-13s13 5 13 10c0 8-10 8-10 15"
      />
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
