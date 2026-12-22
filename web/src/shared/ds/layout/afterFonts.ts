/**
Calls `again` once the page's fonts have finished loading, and whenever more
of them do. What was measured in the fallback font is measured again in the
real one: a box keeps its size when the fonts swap in, but its words do not.
Returns what stops it.
*/
export function afterFonts(again: () => void): () => void {
  if (!('fonts' in document)) return () => undefined;
  let isStopped = false;
  const run = () => {
    if (!isStopped) again();
  };
  void document.fonts.ready.then(run);
  document.fonts.addEventListener('loadingdone', run);
  return () => {
    isStopped = true;
    document.fonts.removeEventListener('loadingdone', run);
  };
}
