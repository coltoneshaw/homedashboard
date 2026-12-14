import type { ReactNode } from 'react';
import classes from './Block.module.css';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

interface BlockProperties {
  /**
  What the block is filled with. `person` takes `personColor`; `dashed` is the
  empty outline that invites adding something.
  */
  fill: 'surface' | 'accent' | 'dark' | 'ground' | 'person' | 'dashed';
  personColor?: string | undefined;
  /**
  Padding in design pixels; 28 when left out.
  */
  pad?: number | undefined;
  as?: 'div' | 'section' | 'article' | 'aside';
  /**
  The screen's own class, for placing and sizing the block in its layout.
  */
  className?: string | undefined;
  children: ReactNode;
}

/**
The outlined, hard-shadowed box every wall screen is built from.
*/
export function Block({
  fill,
  personColor,
  pad,
  as: Tag = 'div',
  className,
  children,
}: BlockProperties) {
  return (
    <Tag
      className={cx(classes, 'root', fill, { className })}
      style={cssVariables({ '--person': personColor, '--block-pad': pad })}
    >
      {children}
    </Tag>
  );
}
