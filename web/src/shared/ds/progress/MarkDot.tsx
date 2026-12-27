/**
The radius of a dot on a marked point of a line.
*/
export const DOT = 5;

/**
A dot on a marked point of a line only, a month say. Recharts asks for every
point; an unmarked one draws nothing.
*/
export function MarkDot({
  cx,
  cy,
  stroke,
  payload,
  index,
}: {
  cx?: number | undefined;
  cy?: number | undefined;
  stroke?: string | undefined;
  payload?: { isMarked?: boolean | undefined } | undefined;
  index?: number | undefined;
}) {
  const isDrawn = cx !== undefined && cy !== undefined && payload?.isMarked === true;
  return isDrawn ? (
    <circle key={index} cx={cx} cy={cy} r={DOT} fill={stroke} stroke="none" />
  ) : (
    <g key={index} />
  );
}
