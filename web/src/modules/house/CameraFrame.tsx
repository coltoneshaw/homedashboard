import { Box, Stack } from '@mantine/core';
import { IconVideoOff } from '@tabler/icons-react';
import { useIsIdle } from '@/shared/board';
import { Icon, Panel, Text } from '@/shared/ds';
import { useCameraPicture, usePictureOn } from './useCameraPicture';
import { useOnScreen } from './useOnScreen';

/**
A camera with no picture: its name, and what the server said when it has one
to say.
*/
export function CameraPlaceholder({ name, sentence }: { name: string; sentence?: string }) {
  return (
    <Panel kind="contrast" p="sm" mih={0} h="100%">
      <Stack gap="xs" h="100%" align="center" justify="center">
        <Icon of={IconVideoOff} size="xl" />
        <Text kind="strong">{name}</Text>
        {sentence ? (
          <Text size="sm" role="alert">
            {sentence}
          </Text>
        ) : null}
      </Stack>
    </Panel>
  );
}

/**
One camera's picture, as new as the server has it. It is asked for only
while it is on screen and the wall is awake. A picture whose last refresh
failed is never left up as if it were live: the sentence takes its place.
*/
export function CameraFrame({ id, name }: { id: string; name: string }) {
  const { reference, isOnScreen } = useOnScreen<HTMLDivElement>();
  const isIdle = useIsIdle();
  const picture = useCameraPicture(id, isOnScreen && !isIdle);
  const shown = picture.isError ? undefined : picture.data;
  const image = usePictureOn(shown);
  if (picture.isError) {
    return (
      <Box ref={reference} h="100%">
        <CameraPlaceholder name={name} sentence={picture.error.message} />
      </Box>
    );
  }
  return (
    <Box ref={reference} h="100%">
      {shown ? (
        <Panel kind="contrast" p={0} mih={0} h="100%" style={{ overflow: 'hidden' }}>
          <img
            ref={image}
            alt={name}
            style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
          />
        </Panel>
      ) : (
        <CameraPlaceholder name={name} />
      )}
    </Box>
  );
}
