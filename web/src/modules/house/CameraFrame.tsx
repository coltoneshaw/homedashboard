import { Box, Group, Stack, VisuallyHidden } from '@mantine/core';
import { IconVideoOff } from '@tabler/icons-react';
import { useIsIdle } from '@/shared/board';
import { Badge, Icon, Panel, Text } from '@/shared/ds';
import { useCameraPicture, usePictureOn } from './useCameraPicture';
import { useOnScreen } from './useOnScreen';

/**
How tall a camera is drawn, picture or not. It never changes with what is in
it (a sentence arriving, a picture replacing it): the list that holds the
cameras counts how many fit from what it drew first. Room for a name of two
lines and a sentence of two (the whole of it is the tooltip).
*/
const CAMERA_HEIGHT = 'calc(var(--mantine-spacing-xl) * 4.8)';

/**
The short card, for a small tile: a name of two lines, no sentence.
*/
const CAMERA_SHORT = 'calc(var(--mantine-spacing-xl) * 2.6)';

/**
A camera with no picture: its name, and what the server said when it has one
to say.
*/
export function CameraPlaceholder({
  name,
  sentence,
  isShort = false,
}: {
  name: string;
  sentence?: string;
  isShort?: boolean;
}) {
  return (
    <Panel
      kind="contrast"
      p="xs"
      h="100%"
      mih={isShort ? CAMERA_SHORT : CAMERA_HEIGHT}
      style={{ overflow: 'hidden' }}
    >
      <Stack gap="xs" h="100%" justify="center" miw={0}>
        <Group gap="xs" wrap="nowrap" align="flex-start">
          <Icon of={IconVideoOff} size="sm" tone="quiet" />
          <Text kind="strong" size="sm" style={{ overflowWrap: 'anywhere' }}>
            {name}
          </Text>
        </Group>
        {sentence && !isShort ? (
          <Text size="xs" role="alert" lineClamp={2} title={sentence}>
            {sentence}
          </Text>
        ) : null}
        {sentence && isShort ? <VisuallyHidden role="alert">{sentence}</VisuallyHidden> : null}
      </Stack>
    </Panel>
  );
}

/**
One camera's picture, as new as the server has it. It is asked for only
while it is on screen and the wall is awake. A picture whose last refresh
failed is never left up as if it were live: the sentence takes its place.
*/
export function CameraFrame({
  id,
  name,
  isShort = false,
}: {
  id: string;
  name: string;
  isShort?: boolean;
}) {
  const { reference, isOnScreen } = useOnScreen<HTMLDivElement>();
  const isIdle = useIsIdle();
  const picture = useCameraPicture(id, isOnScreen && !isIdle);
  const shown = picture.isError ? undefined : picture.data;
  const image = usePictureOn(shown);
  if (picture.isError) {
    return (
      <Box ref={reference} h="100%">
        <CameraPlaceholder name={name} sentence={picture.error.message} isShort={isShort} />
      </Box>
    );
  }
  return (
    <Box ref={reference} h="100%">
      {shown ? (
        <Panel
          kind="contrast"
          p={0}
          pos="relative"
          h="100%"
          mih={isShort ? CAMERA_SHORT : CAMERA_HEIGHT}
          style={{ overflow: 'hidden' }}
        >
          <img
            ref={image}
            alt={name}
            style={{
              position: 'absolute',
              inset: 0,
              width: '100%',
              height: '100%',
              objectFit: 'cover',
              display: 'block',
            }}
          />
          <Badge
            tone="plain"
            pos="absolute"
            bottom="xs"
            left="xs"
            maw="calc(100% - 2 * var(--mantine-spacing-xs))"
          >
            {name}
          </Badge>
        </Panel>
      ) : (
        <CameraPlaceholder name={name} isShort={isShort} />
      )}
    </Box>
  );
}
