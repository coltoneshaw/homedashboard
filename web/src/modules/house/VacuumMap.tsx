import { Panel } from '@/shared/ds';
import { usePictureOn } from './useCameraPicture';
import { useVacuumMap } from './useVacuumMap';

/**
The picture of where a vacuum is cleaning, above the rooms. With no picture
yet, or when the last ask failed, nothing is drawn: the rooms are the pop-out.
*/
export function VacuumMap({ id, name }: { id: string; name: string }) {
  const map = useVacuumMap(id, true);
  const shown = map.isError ? undefined : map.data;
  const image = usePictureOn(shown);
  if (!shown) return null;
  return (
    <Panel kind="contrast" p={0} style={{ overflow: 'hidden' }}>
      <img
        ref={image}
        alt={`Map: ${name}`}
        style={{ display: 'block', width: '100%', maxHeight: '45vh', objectFit: 'contain' }}
      />
    </Panel>
  );
}
