import { act, cleanup, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { usePolledRead } from './usePolledRead';

// The poll the rig pages and the city page read through. The clock is
// vitest's and the tab's visibility a stub, so each case counts the reads the
// hook takes while the tab is shown, while it is hidden, and when it is shown
// again.

const REFRESH_MS = 1_000;

let visibility: DocumentVisibilityState;
let reads: number;

/** A read that answers at once with how many reads have been taken. */
const read = () => Promise.resolve(++reads);

beforeEach(() => {
  vi.useFakeTimers();
  visibility = 'visible';
  reads = 0;
  vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visibility);
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

/** Moves the clock on by ms, letting every answer due by then reach the hook. */
async function wait(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

/** Hides or shows the tab, as the browser does when its user switches tabs. */
function show(state: DocumentVisibilityState) {
  visibility = state;
  act(() => {
    document.dispatchEvent(new Event('visibilitychange'));
  });
}

describe('usePolledRead', () => {
  it('reads on mount and every refreshMs while the tab is shown', async () => {
    const h = renderHook(() => usePolledRead(read, REFRESH_MS));
    await wait(0);
    expect(reads).toBe(1);
    await wait(3 * REFRESH_MS);
    expect(reads).toBe(4);
    expect(h.result.current[0].last).toBe(4);
  });

  it('reads nothing while the tab is hidden, and once when it is shown again', async () => {
    const h = renderHook(() => usePolledRead(read, REFRESH_MS));
    await wait(0);
    show('hidden');
    await wait(5 * REFRESH_MS);
    expect(reads).toBe(1);
    show('visible');
    await wait(0);
    expect(reads).toBe(2);
    expect(h.result.current[0].last).toBe(2);
    await wait(REFRESH_MS);
    expect(reads).toBe(3);
  });
});
