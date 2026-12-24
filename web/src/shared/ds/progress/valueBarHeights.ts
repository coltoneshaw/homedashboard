/**
How tall each bar stands, 0 to 100. The bars start below the smallest value,
so a change of a few percent still shows: the smallest stands half as tall as
the tallest. A zero stands at nothing and equal values all stand full.
*/
export function barHeights(values: readonly number[]): readonly number[] {
  const top = Math.max(...values);
  if (top <= 0) return values.map(() => 0);
  const least = Math.min(...values);
  const floor = Math.max(0, least - (top - least));
  return values.map((value) => {
    if (value <= 0) return 0;
    return top === floor ? 100 : ((value - floor) / (top - floor)) * 100;
  });
}
