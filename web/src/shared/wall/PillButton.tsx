import type { ReactNode } from 'react';
import classes from './PillButton.module.css';
import { cx } from './cx';

interface PillButtonProperties {
  variant: 'dark' | 'surface' | 'accent' | 'outlineOnDark';
  /**
  `xl` is the one big button on a screen, such as the spin.
  */
  size: 'sm' | 'md' | 'lg' | 'xl';
  onPress: () => void;
  disabled?: boolean;
  /**
  What Read to me says for this button, when its text is not enough.
  */
  say?: string | undefined;
  icon?: ReactNode;
  children: ReactNode;
}

/**
A rounded button: Recipe, Send to phone, I finished a book, the spin.
*/
export function PillButton({
  variant,
  size,
  onPress,
  disabled = false,
  say,
  icon,
  children,
}: PillButtonProperties) {
  return (
    <button
      type="button"
      className={cx(classes, 'root', variant, size)}
      disabled={disabled}
      data-say={say}
      onClick={onPress}
    >
      {icon}
      {children}
    </button>
  );
}
