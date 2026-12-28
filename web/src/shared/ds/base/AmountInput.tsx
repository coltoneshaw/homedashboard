import { useEffect, useRef, useState } from 'react';
import { Button } from './Button';
import { NumberField } from './NumberField';
import { Text } from './Text';
import type { AmountField } from './formFields';

/**
Nothing, or a zero: what a word for zero stands in for.
*/
function isZeroLike(held: string): boolean {
  return held === '' || Number(held) === 0;
}

// Said at an amount when a pasted number has a comma that could be a thousands mark or a point.
const COMMA_REFUSAL = 'Use a point for a decimal: 1.25';

interface AmountInputProperties {
  field: Omit<AmountField<unknown>, 'key' | 'isShown'>;
  words: string;
  error: string | undefined;
  write: (next: string) => void;
  ariaLabel?: string;
}

/**
What the draft holds for what is typed: empty for nothing, else the typed number times the scale.
*/
function heldOf(typed: string | number, scale: number): string {
  const isNothing = typed === '' || Number.isNaN(Number(typed));
  return isNothing ? '' : String(Math.round(Number(typed) * scale));
}

/**
What an amount shows for what the draft holds: the held number divided by the scale, or nothing.
*/
function amountShownOf(held: string, scale: number): string | number {
  return held === '' || Number.isNaN(Number(held)) ? '' : Number(held) / scale;
}

/**
An optional number, shown as the person thinks of it (250 lb) and held as the wire has it
("2500"). What is typed stays as typed ("2." keeps its point) until the draft changes from outside.
*/
export function AmountInput({ field, words, error, write, ariaLabel }: AmountInputProperties) {
  const { scale = 1 } = field;
  const decimals = Math.round(Math.log10(scale));
  const [typed, setTyped] = useState<string | number>(() =>
    field.zeroLabel !== undefined && isZeroLike(words) ? '' : amountShownOf(words, scale),
  );
  const [refusal, setRefusal] = useState('');
  // Typed in since the box was last left: the normal number stops standing in for nothing.
  const [isTouched, setIsTouched] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  // A native listener: the paste has to be stopped before the number box reads it.
  useEffect(() => {
    const around = box.current;
    if (!around) return;
    const refuse = (event: ClipboardEvent) => {
      // "1,250" could be one thousand two hundred fifty or 1.25: it is not guessed at.
      if (!/,.*,|,\d{3}(?!\d)/.test(event.clipboardData?.getData('text/plain') ?? '')) return;
      event.preventDefault();
      event.stopPropagation();
      setRefusal(COMMA_REFUSAL);
    };
    around.addEventListener('paste', refuse, { capture: true });
    return () => {
      around.removeEventListener('paste', refuse, { capture: true });
    };
  }, []);
  const shownTyped = heldOf(typed, scale) === words ? typed : amountShownOf(words, scale);
  // A word for zero stands in for nothing and for 0 until a number is typed over it.
  const isWord = field.zeroLabel !== undefined && isZeroLike(words) && typed === '';
  // Nothing held is the normal number, shown as itself so the arrows step from it.
  const isNormal = field.normal !== undefined && isZeroLike(words);
  const normalShown = isTouched ? typed : (field.normal ?? '');
  const valueShown = isNormal ? normalShown : shownTyped;
  const shown = isWord ? '' : valueShown;
  const normalWords = `${String(field.normal)}${field.unit === undefined ? '' : ` ${field.unit}`}`;
  return (
    <div ref={box}>
      <NumberField
        {...(ariaLabel === undefined
          ? { label: field.label, description: field.description }
          : { 'aria-label': ariaLabel, hideControls: true })}
        required={field.isRequired === true}
        allowDecimal={decimals > 0}
        decimalScale={decimals}
        allowNegative={field.min < 0}
        min={field.min}
        max={field.max}
        step={field.step ?? 1}
        // Out of range is said under the field when the form is sent, not quietly changed.
        clampBehavior="none"
        value={shown}
        error={refusal === '' ? error : refusal}
        {...(isWord && { placeholder: field.zeroLabel })}
        onBlur={() => {
          // Left at nothing or 0, the word comes back.
          if (field.zeroLabel !== undefined && isZeroLike(words)) setTyped('');
          if (isZeroLike(words)) setIsTouched(false);
        }}
        {...(field.unit !== undefined &&
          ariaLabel === undefined && {
            rightSection: (
              <Text size="sm" tone="quiet">
                {field.unit}
              </Text>
            ),
            // As wide as its letters ('lb', 'min', 'km/h'), never touching the edge.
            rightSectionWidth: `calc(${String(field.unit.length)}ch + var(--mantine-spacing-md))`,
            rightSectionPointerEvents: 'none' as const,
          })}
        onChange={(next) => {
          setRefusal('');
          setTyped(next);
          setIsTouched(true);
          // The normal number typed is held as nothing, as if it had never changed.
          const isNormalTyped = next !== '' && Number(next) === field.normal;
          write(isNormalTyped ? '' : heldOf(next, scale));
        }}
      />
      {!isNormal && ariaLabel === undefined && field.normal !== undefined ? (
        <Button
          kind="bare"
          size="xs"
          mt="xs"
          onClick={() => {
            setTyped('');
            setIsTouched(false);
            setRefusal('');
            write('');
          }}
        >
          Reset to {normalWords}
        </Button>
      ) : null}
    </div>
  );
}
