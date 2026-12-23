import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { Integration } from '@/lib/wire';
import { Button, Panel, Text } from '@/shared/ds';
import { ChoiceSave } from './NeedsChoice';
import { testWords } from './integrationWords';
import { useImmichAlbums, useImmichPreview } from './useIntegrations';

// The setting that keeps the picked album's id.
const ALBUM = 'album';

// A photo's box, fixed, so the card does not move while the pictures load.
const BOX = 88;

/**
Up to six photos of the album that is chosen, each in a box of its own in the
photo's color until the picture is in. The album's name is said beside them,
so the pictures themselves say nothing.
*/
function Preview({ id, name }: { id: string; name: string }) {
  const preview = useImmichPreview(id);
  if (preview.isPending) {
    return (
      <Text size="sm" tone="quiet" role="status">
        Loading photos.
      </Text>
    );
  }
  if (preview.isError) {
    return (
      <Text size="sm" tone="attention" role="alert">
        {preview.error.message}
      </Text>
    );
  }
  if (preview.data.state !== 'connected') {
    return (
      <Text size="sm" tone="attention" role="alert">
        {testWords(preview.data.state, preview.data.missing).words}
      </Text>
    );
  }
  if (preview.data.photos.length === 0) {
    return (
      <Text size="sm" tone="quiet">
        No photos in {name}.
      </Text>
    );
  }
  return (
    <Stack gap="xs">
      <Text size="sm" tone="quiet">
        Photos from {name}
      </Text>
      <Group gap="xs" role="list" aria-label={`Photos from ${name}`}>
        {preview.data.photos.map((photo) => (
          <Box
            key={photo.id}
            role="listitem"
            w={BOX}
            h={BOX}
            style={{ background: photo.color, borderRadius: 4, overflow: 'hidden' }}
          >
            <img
              src={`${photo.url}?size=small`}
              alt=""
              width={BOX}
              height={BOX}
              loading="lazy"
              style={{ objectFit: 'cover', display: 'block' }}
            />
          </Box>
        ))}
      </Group>
    </Stack>
  );
}

/**
The album the wall plays, the second step of setting Immich up: it is picked
only after the address and key are saved and Immich answers, and never in the
same Save as an address. Once one is picked it is said by name with Change;
the list is Immich's own, up to 200 of it, and the photos of the one chosen
show before Save.
*/
export function AlbumPick({ integration }: { integration: Integration }) {
  const field = integration.fields.find((each) => each.key === ALBUM);
  const [isChanging, setIsChanging] = useState(false);
  const isPicked = (field?.value ?? '') !== '';
  // Only once Immich is set up and has been tried: the step comes after the
  // address and key are saved. A failing card keeps it, to pick again.
  const isReady = integration.state === 'connected' || integration.state === 'failing';
  const isOpen = isReady && field !== undefined && (!isPicked || isChanging);
  const albums = useImmichAlbums(isOpen);
  if (field === undefined || !isReady) return null;
  const heard = albums.data;
  const options = (heard?.albums ?? []).map((album) => ({
    value: album.id,
    label: `${album.name} (${String(album.count)})`,
  }));
  const nameOf = (id: string) => heard?.albums.find((album) => album.id === id)?.name ?? '';
  return (
    <Panel kind="outlined" p="md">
      <Stack gap="sm">
        <Text kind="label">Album</Text>
        {isPicked && !isChanging ? (
          <Group justify="space-between" wrap="nowrap" gap="md">
            <Text style={{ overflowWrap: 'anywhere' }}>
              {field.valueName ?? 'An album'}
              {field.valueCount === undefined
                ? ''
                : ` · ${String(field.valueCount)} ${field.valueCount === 1 ? 'photo' : 'photos'}`}
            </Text>
            <Button
              kind="quiet"
              onClick={() => {
                setIsChanging(true);
              }}
            >
              Change
            </Button>
          </Group>
        ) : null}
        {isOpen && albums.isPending ? (
          <Text size="sm" tone="quiet" role="status">
            Asking Immich for its albums.
          </Text>
        ) : null}
        {isOpen && albums.isError ? (
          <Text size="sm" tone="attention" role="alert">
            {albums.error.message}
          </Text>
        ) : null}
        {isOpen && heard !== undefined && heard.state !== 'connected' ? (
          <Text size="sm" tone="attention" role="alert">
            {testWords(heard.state, heard.missing).words}
          </Text>
        ) : null}
        {isOpen && heard?.state === 'connected' ? (
          <Stack gap="sm">
            {heard.more ? (
              <Text size="sm" tone="quiet">
                Immich has more albums than the first {String(heard.albums.length)}. Only these are
                listed.
              </Text>
            ) : null}
            {options.length === 0 ? (
              <Text size="sm" tone="quiet">
                Nothing to pick from.
              </Text>
            ) : (
              <ChoiceSave
                integration={integration}
                field={ALBUM}
                label="Pick an album"
                options={options}
                isSearchable
                current={field.value}
                isSameBlocked
                onSaved={() => {
                  setIsChanging(false);
                }}
                busyWords="Saving. Immich is being read."
                {...(isPicked && {
                  onCancel: () => {
                    setIsChanging(false);
                  },
                })}
              >
                {(id) => (id === '' ? null : <Preview id={id} name={nameOf(id) || 'this album'} />)}
              </ChoiceSave>
            )}
          </Stack>
        ) : null}
      </Stack>
    </Panel>
  );
}
