import { Link } from 'react-router';
import type { StarBank } from '@/lib/wire';
import { Star } from './Star';
import classes from './StarBankSummary.module.css';
import { cx } from './cx';

function spinLine(starsToSpin: number): string {
  if (starsToSpin <= 0) return 'Enough stars for a surprise spin';
  if (starsToSpin === 1) return '1 more star for a surprise spin';
  return `${starsToSpin} more stars for a surprise spin`;
}

interface StarBankSummaryProperties {
  bank: StarBank;
  /**
  Adds the Reward shop button, going here.
  */
  to?: string | undefined;
}

/**
The family's star bank in two lines: how many stars, and how far to a spin.
*/
export function StarBankSummary({ bank, to }: StarBankSummaryProperties) {
  return (
    <div className={cx(classes, 'root')}>
      <div className={cx(classes, 'row')}>
        <Star size={84} fill="dark" />
        <span className={cx(classes, 'count')}>{bank.balance}</span>
        <span className={cx(classes, 'unit')}>{bank.balance === 1 ? 'star' : 'stars'}</span>
        {to !== undefined && (
          <Link to={to} className={cx(classes, 'shop')}>
            Reward shop
          </Link>
        )}
      </div>
      <p className={cx(classes, 'line')}>{spinLine(bank.starsToSpin)}</p>
    </div>
  );
}
