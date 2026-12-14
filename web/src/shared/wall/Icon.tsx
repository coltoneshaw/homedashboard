import { type IconName, iconShapes } from './iconPaths';

interface IconProperties {
  name: IconName;
  /**
  Design pixels; 30 is the dock's size.
  */
  size?: number;
}

/**
One of the wall's line icons, in the current text colour. Decorative: the
thing it sits in carries the words.
*/
export function Icon({ name, size = 30 }: IconProperties) {
  const side = `calc(var(--u, 1px) * ${size})`;
  return (
    <svg
      aria-hidden="true"
      data-icon={name}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2.4}
      strokeLinecap="round"
      strokeLinejoin="round"
      style={{ width: side, height: side, flexShrink: 0 }}
    >
      {iconShapes[name].map((shape, index) => {
        if ('path' in shape) return <path key={index} d={shape.path} />;
        if ('circle' in shape) {
          const [cx, cy, r] = shape.circle;
          return <circle key={index} cx={cx} cy={cy} r={r} />;
        }
        const [x, y, width, height, rx] = shape.rect;
        return <rect key={index} x={x} y={y} width={width} height={height} rx={rx} />;
      })}
    </svg>
  );
}
