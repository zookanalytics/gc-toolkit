import { useCallback } from 'react';
import type { Response as RigResponse } from './document.gen';
import { readRig } from './read';
import { usePolledRead, type ReadState } from './usePolledRead';

// The service serves one rig's document from its cache for a minute
// (server.RigBoardTTL), so reading more often than every half minute re-reads
// the same bytes.
export const REFRESH_MS = 30_000;

export type RigDocumentState = ReadState<RigResponse>;

/** One rig's document, read through usePolledRead with REFRESH_MS as its interval. */
export function useRigDocument(rig: string): [RigDocumentState, () => void] {
  const read = useCallback((signal: AbortSignal) => readRig(rig, signal), [rig]);
  return usePolledRead(read, REFRESH_MS);
}
