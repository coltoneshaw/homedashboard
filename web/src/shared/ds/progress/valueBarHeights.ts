/**
The values a history draws: a value that is not a finite number (NaN, an
infinity) is left out, so it is neither drawn nor said. A missed session is
not a value at all: the caller leaves it out.
*/
export function drawnValues(values: readonly number[]): readonly number[] {
  return values.filter((value) => Number.isFinite(value));
}

/**
How tall each bar stands, 0 to 100, for finite values. The floor the bars
stand on is the smallest value less the spread from it to the tallest, and
never lower than zero: [240, 245] stands 50 and 100, so a five-pound step
shows; [10, 100] stands 10 and 100; any zero puts the floor at zero. A value
at or below zero is a bar of nothing, and equal values all stand full. The
bars are for values of zero or more: a negative is drawn as zero.
*/
export function barHeights(values: readonly number[]): readonly number[] {
  if (values.length === 0) return [];
  const top = Math.max(...values);
  if (top <= 0) return values.map(() => 0);
  const least = Math.min(...values);
  const floor = Math.max(0, least - (top - least));
  return values.map((value) => {
    if (value <= 0) return 0;
    return top === floor ? 100 : ((value - floor) / (top - floor)) * 100;
  });
}
