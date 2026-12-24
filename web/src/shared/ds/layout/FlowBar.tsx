import { useEffect } from 'react';
import { Button } from '../base/Button';
import { pick } from '../internal/pick';
import classes from './FlowBar.module.css';

interface FlowBarProperties {
  /**
  Goes back a step. Left out on the first step.
  */
  onBack?: () => void;
  /**
  The words on Back, when it is not Back: "Later".
  */
  backLabel?: string;
  /**
  Skips this step. Left out where a step cannot be skipped.
  */
  onSkip?: () => void;
  /**
  The words on the one strong button: "Next", "Open the wall". Left out where a step
  can only be skipped, and then Skip is the strong button.
  */
  next?: string;
  /**
  Presses Next. Left out when Next submits the form with the id in `form`.
  */
  onNext?: () => void;
  /**
  The id of a form that Next submits, so the bar sits apart from the form.
  */
  form?: string;
  /**
  Next is waiting for the server.
  */
  isBusy?: boolean;
  /**
  Next cannot be pressed yet.
  */
  isDisabled?: boolean;
}

/**
The Back, Skip and Next of a flow of steps, fixed at the foot of the screen
with the same room left under the page, so the last field is never behind
it. A field that takes focus under the bar (the on-screen keyboard raised
at the foot of a short screen) is scrolled clear of it. Next is the only
strong button.
*/
export function FlowBar({
  onBack,
  backLabel = 'Back',
  onSkip,
  next,
  onNext,
  form,
  isBusy,
  isDisabled,
}: FlowBarProperties) {
  useEffect(() => {
    const clear = (event: FocusEvent) => {
      const target = event.target;
      if (!(target instanceof HTMLElement)) return;
      const bar = document.querySelector<HTMLElement>('[data-flow-bar]');
      if (!bar || bar.contains(target)) return;
      if (target.getBoundingClientRect().bottom > bar.getBoundingClientRect().top) {
        target.scrollIntoView({ block: 'center' });
      }
    };
    document.addEventListener('focusin', clear);
    return () => {
      document.removeEventListener('focusin', clear);
    };
  }, []);
  return (
    <>
      <div className={pick(classes, 'spacer')} aria-hidden="true" />
      <div className={pick(classes, 'bar')} data-flow-bar="">
        <div className={pick(classes, 'row')}>
          {onBack ? (
            <Button kind="quiet" className={pick(classes, 'start')} onClick={onBack}>
              {backLabel}
            </Button>
          ) : null}
          {onSkip ? (
            <Button
              kind={next === undefined ? 'primary' : 'bare'}
              className={pick(classes, next === undefined ? 'next' : 'skip')}
              onClick={onSkip}
            >
              Skip
            </Button>
          ) : null}
          {next === undefined ? null : (
            <Button
              className={pick(classes, 'next')}
              type={form ? 'submit' : 'button'}
              {...(form !== undefined && { form })}
              {...(onNext && { onClick: onNext })}
              loading={isBusy === true}
              disabled={isDisabled === true}
            >
              {next}
            </Button>
          )}
        </div>
      </div>
    </>
  );
}
