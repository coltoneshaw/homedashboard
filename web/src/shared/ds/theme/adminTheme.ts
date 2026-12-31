import {
  Autocomplete,
  ActionIcon,
  Avatar,
  Button,
  Checkbox,
  createTheme,
  DEFAULT_THEME,
  Input,
  Menu,
  Modal,
  Pill,
  Select,
  Switch,
} from '@mantine/core';
import { coral, surfaces } from './tokens';
import { CLOSE_LABEL, touchClasses } from './touchClasses';

/**
Admin is plain, stock Mantine on purpose [ADM-5].
*/
export const adminTheme = createTheme({
  primaryColor: 'indigo',
  // Words are a dark gray, never pure black: black is kept for nothing at all,
  // so a page of names does not read as heavier than what can be pressed on it.
  black: DEFAULT_THEME.colors.gray[8],
  defaultRadius: 'md',
  // The two colors a message can ask for that stock Mantine has no name for.
  colors: { coral, sun: DEFAULT_THEME.colors.yellow },
  components: {
    // A person's color is a pale fill, so under stock Mantine's light variant the initial is
    // that same pale color on a faint tint. Admin draws the fill itself, with dark initials.
    Avatar: Avatar.extend({
      defaultProps: { variant: 'filled' },
      vars: () => ({ root: { '--avatar-color': surfaces.light.text } }),
    }),
    Button: Button.extend({ classNames: touchClasses.button }),
    ActionIcon: ActionIcon.extend({ classNames: touchClasses.actionIcon }),
    Modal: Modal.extend({
      defaultProps: { closeButtonProps: { 'aria-label': CLOSE_LABEL } },
      classNames: touchClasses.modal,
    }),
    Input: Input.extend({ classNames: touchClasses.input }),
    Select: Select.extend({ classNames: touchClasses.combobox }),
    Autocomplete: Autocomplete.extend({ classNames: touchClasses.combobox }),
    Pill: Pill.extend({ classNames: touchClasses.pill }),
    Switch: Switch.extend({ classNames: touchClasses.switch }),
    Checkbox: Checkbox.extend({ classNames: touchClasses.checkbox }),
    Menu: Menu.extend({ classNames: touchClasses.menu }),
    // Badges carry status words that Mantine otherwise clips with an ellipsis
    // inside table cells. Let every badge size to its text.
    Badge: {
      styles: { root: { maxWidth: 'none' }, label: { overflow: 'visible' } },
    },
  },
});
