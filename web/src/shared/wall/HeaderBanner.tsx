import type { ReactNode } from 'react';
import { Link } from 'react-router';
import { useSession } from '@/shared/session/useSession';
import { Banner } from '@/shared/theme/Banner';
import { useTheme } from '@/shared/theme/useTheme';
import { formatClock, formatLongDate } from '@/shared/time/format';
import { useNow } from '@/shared/time/useNow';
import classes from './HeaderBanner.module.css';
import { Pill } from './Pill';
import { cx } from './cx';

interface HeaderBannerProperties {
  /**
  "34° and cloudy · high of 41°", or "Weather not connected".
  */
  weatherText?: string | undefined;
  /**
  "18 stars · 2 of 22 jobs done". A theme's greeting takes its place.
  */
  statusText?: string | undefined;
  /**
  "2027 · Intentional"; left out when there is no plan for the year.
  */
  yearLabel?: string | undefined;
  /**
  Where the year chip goes.
  */
  yearTo?: string | undefined;
}

/**
Today's header: the clock and the date, then the weather, how the week is
going, and the year. The clock, the date, the banner and the greeting come
from the session and the active theme, so a themed day needs nothing from the
screen.
*/
export function HeaderBanner({
  weatherText,
  statusText,
  yearLabel,
  yearTo,
}: HeaderBannerProperties) {
  const { timezone } = useSession();
  const { theme } = useTheme();
  const now = useNow();

  let status: ReactNode = null;
  if (theme.greeting !== '') {
    status =
      theme.bannerBg === null ? (
        <Pill tone="accent" size="lg">
          {theme.greeting}
        </Pill>
      ) : (
        <span className={cx(classes, 'greeting')}>{theme.greeting}</span>
      );
  } else if (statusText !== undefined && statusText !== '') {
    status = (
      <Pill tone="accent" size="lg">
        {statusText}
      </Pill>
    );
  }

  let year: ReactNode = null;
  if (yearLabel !== undefined && yearLabel !== '') {
    year =
      yearTo === undefined ? (
        <span className={cx(classes, 'year')}>{yearLabel}</span>
      ) : (
        <Link to={yearTo} className={cx(classes, 'year')}>
          {yearLabel}
        </Link>
      );
  }

  return (
    <header>
      <Banner size="header">
        <div className={cx(classes, 'left')}>
          <h1 className={cx(classes, 'clock')}>{formatClock(now, timezone)}</h1>
          <span className={cx(classes, 'date')}>{formatLongDate(now, timezone)}</span>
        </div>
        <div className={cx(classes, 'right')}>
          {weatherText !== undefined && weatherText !== '' && (
            <Pill tone="surface" size="lg">
              {weatherText}
            </Pill>
          )}
          {status}
          {year}
        </div>
      </Banner>
    </header>
  );
}
