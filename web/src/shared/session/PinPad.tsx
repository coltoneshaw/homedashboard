import { useEffect, useState } from 'react';
import { cx } from '@/shared/wall/cx';
import classes from './PinPad.module.css';

const MIN_DIGITS = 4;
const MAX_DIGITS = 8;
const DIGIT_KEYS = ['1', '2', '3', '4', '5', '6', '7', '8', '9'];

interface PinPadProperties {
  title: string;
  /**
  The server's sentence after a wrong PIN or a lockout.
  */
  error?: string | undefined;
  /**
  True while a PIN is being checked.
  */
  busy?: boolean;
  /**
  True while this person is locked out: the keys stop working.
  */
  locked?: boolean;
  onSubmit: (pin: string) => void;
  onCancel: () => void;
}

/**
Ten big keys for a 4 to 8 digit PIN. Nothing takes focus by itself, so a
screen reader or a kiosk keyboard is not pulled here; a keyboard that is
there can still type the digits.

It looks like the wall inside the wall and like plain Mantine in Admin.
*/
export function PinPad({
  title,
  error,
  busy = false,
  locked = false,
  onSubmit,
  onCancel,
}: PinPadProperties) {
  const [digits, setDigits] = useState('');
  const isBlocked = busy || locked;
  const isReady = digits.length >= MIN_DIGITS && !isBlocked;

  const press = (digit: string) => {
    if (!isBlocked)
      setDigits((current) => (current.length < MAX_DIGITS ? current + digit : current));
  };
  const erase = () => {
    setDigits((current) => current.slice(0, -1));
  };
  const submit = () => {
    if (!isReady) return;
    onSubmit(digits);
    setDigits('');
  };

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (/^\d$/.test(event.key)) press(event.key);
      else if (event.key === 'Backspace') erase();
      else if (event.key === 'Enter') submit();
    };
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('keydown', onKey);
    };
  });

  const count = digits.length;
  return (
    <div className={cx(classes, 'root')}>
      <p className={cx(classes, 'title')}>{title}</p>
      <div className={cx(classes, 'dots')} role="status">
        <span className={cx(classes, 'hidden')}>
          {count === 1 ? '1 digit entered' : `${count} digits entered`}
        </span>
        {Array.from({ length: Math.max(count, MIN_DIGITS) }, (_, index) => (
          <span
            key={index}
            aria-hidden="true"
            className={cx(classes, 'dot', index < count && 'dotFilled')}
          />
        ))}
      </div>
      {error !== undefined && (
        <p className={cx(classes, 'error')} role="alert">
          {error}
        </p>
      )}
      <div className={cx(classes, 'keys')}>
        {DIGIT_KEYS.map((digit) => (
          <button
            key={digit}
            type="button"
            className={cx(classes, 'key')}
            disabled={isBlocked}
            onClick={() => {
              press(digit);
            }}
          >
            {digit}
          </button>
        ))}
        <button
          type="button"
          className={cx(classes, 'key', 'word')}
          disabled={count === 0}
          onClick={erase}
        >
          Undo
        </button>
        <button
          type="button"
          className={cx(classes, 'key')}
          disabled={isBlocked}
          onClick={() => {
            press('0');
          }}
        >
          0
        </button>
        <button
          type="button"
          className={cx(classes, 'key', 'word', 'go')}
          disabled={!isReady}
          onClick={submit}
        >
          Unlock
        </button>
      </div>
      <button type="button" className={cx(classes, 'cancel')} onClick={onCancel}>
        Not now
      </button>
    </div>
  );
}
