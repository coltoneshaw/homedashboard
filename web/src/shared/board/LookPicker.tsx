import { Box, Group, Stack } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Form, Icon, pick, Text } from '@/shared/ds';
import { useFrame } from './frame';
import classes from './LookPicker.module.css';
import { TilePreview } from './TilePreview';
import type { Placement, SettingsProperties, Widget } from './widget';

interface LookPickerProperties {
  /**
  The widget, with two looks or more.
  */
  widget: Widget;
  placement: Placement;
  /**
  The look the tile kept, when it kept one.
  */
  kept: string | undefined;
  onChange: (next: unknown) => void;
  onDraft?: (next: unknown) => void;
  onCancel?: () => void;
  /**
  The widget's own settings panel, for a widget with something else to set.
  */
  renderOwn?: (own: SettingsProperties<unknown>) => ReactNode;
}

const noValues = {};

/**
Picks how a tile is drawn: each look drawn small with its name, as the
gallery shows a widget, then the widget's own settings when it has any. What
is picked is kept as `look` in the tile's settings beside the rest.
*/
export function LookPicker({
  widget,
  placement,
  kept,
  onChange,
  onDraft,
  onCancel,
  renderOwn,
}: LookPickerProperties) {
  const frame = useFrame();
  const first = widget.looks[0]?.id ?? '';
  const [look, setLook] = useState(
    widget.looks.some((each) => each.id === kept) ? (kept ?? first) : first,
  );
  const [own, setOwn] = useState<unknown>(placement.settings);
  return (
    <Stack gap="md">
      <Stack gap="xs">
        <Text kind="strong">Look</Text>
        <Group gap="md" align="flex-start" role="radiogroup" aria-label="Look">
          {widget.looks.map((each) => (
            <Box key={each.id} className={pick(classes, 'card')}>
              <TilePreview
                widget={widget}
                placement={{ ...placement, settings: withLook(own, each.id) }}
                subject={frame?.subject}
                isSmall
              />
              <Group gap="xs" wrap="nowrap">
                {each.id === look && <Icon of={IconCheck} size="sm" tone="active" />}
                <Text kind="strong">{each.name}</Text>
              </Group>
              <Box
                component="button"
                type="button"
                role="radio"
                aria-checked={each.id === look}
                aria-label={each.name}
                className={pick(classes, 'cover')}
                onClick={() => {
                  setLook(each.id);
                  onDraft?.(withLook(own, each.id));
                }}
              />
            </Box>
          ))}
        </Group>
      </Stack>
      {renderOwn ? (
        renderOwn({
          settings: own,
          onChange: (next) => {
            onChange(withLook(next, look));
          },
          onDraft: (next) => {
            setOwn(next);
            onDraft?.(withLook(next, look));
          },
          ...(onCancel && { onCancel }),
        })
      ) : (
        <Form
          fields={[]}
          value={noValues}
          onChange={() => undefined}
          onSubmit={() => {
            onChange(withLook(own, look));
          }}
          {...(onCancel && { onCancel })}
        />
      )}
    </Stack>
  );
}

// The settings with the look put beside the rest.
function withLook(settings: unknown, look: string): Record<string, unknown> {
  return { ...(typeof settings === 'object' && settings), look };
}
