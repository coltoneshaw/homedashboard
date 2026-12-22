import { pick } from '../internal/pick';
import classes from './phoneType.module.css';

/**
The roles of the phone type scale (phoneTypePx in tokens.ts). A shared text part
says which role its words play; below the phone breakpoint it is drawn at that role's size.
*/
export type PhoneRole = 'pageTitle' | 'itemName' | 'bigNumber' | 'body';

export function phoneRoleClass(role: PhoneRole): string {
  return pick(classes, role);
}
