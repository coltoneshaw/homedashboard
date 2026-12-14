import { Star } from './Star';
import classes from './StarPrice.module.css';
import { cx } from './cx';

interface StarPriceProperties {
  price: number;
  size?: 'sm' | 'md';
}

/**
What a reward costs: a small star and the number.
*/
export function StarPrice({ price, size = 'md' }: StarPriceProperties) {
  return (
    <span
      role="img"
      aria-label={price === 1 ? '1 star' : `${price} stars`}
      className={cx(classes, 'root', size)}
    >
      <Star size={size === 'md' ? 22 : 18} fill="dark" />
      {price}
    </span>
  );
}
