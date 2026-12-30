// The rig board's page. One rig a page, with the rig in the address
// (?rig=<name>); with no rig there, the page lists the city's rigs as links,
// and ?city is the city's page (src/cityboard). Nothing rolls up across rigs.
//
// The page reads one document per rig (GET <mount>/helm/rigs/{rig}), which
// decides every group, signal, count, ask, section and order, and lays it out
// as four pages: Epics, Needs you, Work queue and Unprioritized. It derives no
// state of its own.

import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { ActuateError, accept, engage, type ActuateResult } from '../actuate/client';
import { CityPage } from '../cityboard/CityPage';
import type { Asked, NeedKind, Response as RigResponse } from './document.gen';
import { EpicsPage, MatchesPage, NeedsYouPage, UnprioritizedPage, WorkQueuePage } from './pages';
import { SidePanel } from './Panel';
import { CITY_ADDRESS, READ_TIMEOUT_MS, cityFromAddress, readRigs, rigAddress, rigFromAddress } from './read';
import { Note } from './rows';
import { useCopy } from './useCopy';
import { useRigDocument, type RigDocumentState } from './useRigDocument';
import { ViewContext, entryKey, type PanelEntry, type View, type WriteAnswer } from './view';

/** The page the address names: a rig's board, the city's page, or the city's
 *  rigs. */
export function Page() {
  const rig = rigFromAddress(window.location.search);
  if (rig !== null) return <RigBoard rig={rig} />;
  return cityFromAddress(window.location.search) ? <CityPage /> : <RigList />;
}

type Tab = 'epics' | 'needs' | 'queue' | 'desk';

const TABS: { tab: Tab; label: string }[] = [
  { tab: 'epics', label: 'Epics' },
  { tab: 'needs', label: 'Needs you' },
  { tab: 'queue', label: 'Work queue' },
  { tab: 'desk', label: 'Unprioritized' },
];

function Brand() {
  return <span className="brand">helm</span>;
}

/** With no rig in the address: the city's rigs, each a link to its page. */
function RigList() {
  const [state, setState] = useState<{ rigs?: string[]; failure?: string }>({});
  useEffect(() => {
    document.title = 'helm';
    const ctl = new AbortController();
    let timedOut = false;
    const timer = window.setTimeout(() => {
      timedOut = true;
      ctl.abort();
    }, READ_TIMEOUT_MS);
    readRigs(ctl.signal)
      .then((r) => setState({ rigs: r.rigs }))
      .catch((cause: unknown) => {
        // A read the page dropped on leaving reports nothing.
        if (ctl.signal.aborted && !timedOut) return;
        setState({
          failure: timedOut
            ? 'the board service did not answer within a minute'
            : cause instanceof Error
              ? cause.message
              : String(cause),
        });
      })
      .finally(() => window.clearTimeout(timer));
    return () => {
      window.clearTimeout(timer);
      ctl.abort();
    };
  }, []);
  return (
    <div className="page">
      <header className="bar">
        <Brand />
        <nav aria-label="City and rigs" className="rig-nav">
          <a href={CITY_ADDRESS} title="What doctor found in its last run">
            City
          </a>
          <span className="rig-current">Rigs</span>
        </nav>
      </header>
      <main className="main">
        {state.failure !== undefined && (
          <p className="status status--failed" role="alert">
            The city's rigs could not be read: {state.failure}
          </p>
        )}
        {state.rigs === undefined && state.failure === undefined && <Note>Reading the city's rigs…</Note>}
        {state.rigs !== undefined && (
          <nav aria-label="Rigs" className="rig-list">
            <h1>Rigs</h1>
            <ul>
              {state.rigs.map((rig) => (
                <li key={rig}>
                  <a href={rigAddress(rig)}>{rig}</a>
                </li>
              ))}
            </ul>
            {state.rigs.length === 0 && <Note>The city lists no rig.</Note>}
          </nav>
        )}
      </main>
    </div>
  );
}

function RigBoard({ rig }: { rig: string }) {
  const [state, refresh] = useRigDocument(rig);
  const [tab, setTab] = useState<Tab>('epics');
  const [query, setQuery] = useState('');
  const [open, setOpenState] = useState<Record<string, boolean>>({});
  // The kind of need each Needs you view shows alone, by the view's key.
  const [kinds, setKinds] = useState<Record<string, NeedKind>>({});
  // The side panel's entries, newest first.
  const [entries, setEntries] = useState<PanelEntry[]>([]);
  const [copied, copy] = useCopy();
  // The number of the latest click that made or updated an entry.
  const clicks = useRef(0);

  useEffect(() => {
    document.title = `helm · ${rig}`;
  }, [rig]);

  const doc = state.last?.board;

  // A click's entry goes on top of the side panel, in place of the entry it
  // updates, so the latest click reads first.
  const place = useCallback((entry: PanelEntry) => {
    setEntries((prev) => [entry, ...prev.filter((e) => entryKey(e) !== entryKey(entry))]);
  }, []);

  // A write's answer goes in the entry its click made, and nowhere once that
  // entry closed or a later click updated it. The page reads the board again
  // either way: an engage that succeeded changed it, and an accept may have
  // changed it whatever it answered, since Accept can refuse after its own
  // writes, such as an answer it took back by reopening the question.
  const startWrite = useCallback(
    (kind: 'engage' | 'accept', bead: string, title: string) => {
      const click = ++clicks.current;
      const run: (bead: string) => Promise<ActuateResult> = kind === 'engage' ? engage : accept;
      place({ kind, bead, title, click, answer: { phase: 'running' } });
      const land = (answer: WriteAnswer) =>
        setEntries((prev) => prev.map((e) => (e.click === click && e.kind !== 'discuss' ? { ...e, answer } : e)));
      run(bead)
        .then((result) => {
          refresh();
          land({ phase: 'done', result });
        })
        .catch((cause: unknown) => {
          if (kind === 'accept') refresh();
          const error =
            cause instanceof ActuateError
              ? cause
              : new ActuateError(0, 'internal', cause instanceof Error ? cause.message : String(cause));
          land({ phase: 'failed', error });
        });
    },
    [refresh, place],
  );

  const view = useMemo<View | null>(() => {
    if (doc === undefined) return null;
    // A click on a row whose write still runs sends nothing more.
    const running = (kind: 'engage' | 'accept', bead: string) =>
      entries.some((e) => e.kind !== 'discuss' && e.kind === kind && e.bead === bead && e.answer.phase === 'running');
    return {
      doc,
      isOpen: (key, def) => (key in open ? open[key] : def),
      flip: (key, def) => setOpenState((prev) => ({ ...prev, [key]: !(key in prev ? prev[key] : def) })),
      setOpen: (parts) => setOpenState((prev) => ({ ...prev, ...parts })),
      kindShown: (key) => kinds[key],
      showKind: (key, kind) =>
        setKinds((prev) => {
          const next = { ...prev };
          if (next[key] === kind) delete next[key];
          else next[key] = kind;
          return next;
        }),
      copy,
      copied,
      show: (id) => setQuery(id),
      discuss: (bead, title) => place({ kind: 'discuss', bead, title, click: ++clicks.current }),
      engage: (bead, title) => {
        if (!running('engage', bead)) startWrite('engage', bead, title);
      },
      accept: (question, title) => {
        if (!running('accept', question)) startWrite('accept', question, title);
      },
    };
  }, [doc, open, kinds, copy, copied, entries, place, startWrite]);

  const closeEntry = (key: string) => setEntries((prev) => prev.filter((e) => entryKey(e) !== key));

  const needs = doc?.needs_you.count ?? 0;
  let content: ReactNode = null;
  if (view !== null) {
    if (query.trim() !== '') {
      content = <MatchesPage query={query} onBack={() => setQuery('')} />;
    } else {
      content = {
        epics: <EpicsPage />,
        needs: <NeedsYouPage />,
        queue: <WorkQueuePage />,
        desk: <UnprioritizedPage />,
      }[tab];
    }
  }

  return (
    <div className="page">
      <header className="bar">
        <Brand />
        <nav aria-label="Rig" className="rig-nav">
          <a href={CITY_ADDRESS} title="What doctor found in its last run">
            City
          </a>
          <a href="./" title="All of the city's rigs">
            Rigs
          </a>
          <span className="rig-current">{rig}</span>
        </nav>
        <nav aria-label="Pages" className="tabs">
          {TABS.map((t) => {
            const on = tab === t.tab && query.trim() === '';
            return (
              <button
                key={t.tab}
                type="button"
                className={on ? 'tab tab--on' : 'tab'}
                aria-pressed={on}
                onClick={() => {
                  setTab(t.tab);
                  setQuery('');
                }}
              >
                <span>{t.label}</span>
                {t.tab === 'needs' && doc !== undefined && (
                  <span className={needs > 0 ? 'pill pill--on' : 'pill'}>{needs}</span>
                )}
              </button>
            );
          })}
        </nav>
        <input
          type="search"
          className="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search this rig"
          aria-label="Search this rig"
        />
      </header>
      <div className="body">
        <main className="main">
          <ReadStatus rig={rig} state={state} />
          {view !== null && <ViewContext.Provider value={view}>{content}</ViewContext.Provider>}
        </main>
        {entries.length > 0 && <SidePanel entries={entries} onClose={closeEntry} onWrote={refresh} />}
      </div>
    </div>
  );
}

function timeOf(at: string | Date): string {
  const d = typeof at === 'string' ? new Date(at) : at;
  return Number.isNaN(d.getTime()) ? String(at) : d.toLocaleTimeString();
}

/** The time of day of at, with its date when it falls on another day than the
 *  read at readAt. */
function whenOf(at: string, readAt: string): string {
  const d = new Date(at);
  if (Number.isNaN(d.getTime())) {
    return at;
  }
  return d.toDateString() === new Date(readAt).toDateString() ? d.toLocaleTimeString() : d.toLocaleString();
}

/** When GitHub was last asked about the rig's pull requests, as the read at
 *  readAt judged it: the start of the newest pass of the rig's pr-poll order
 *  that exited 0, stale past three of the order's intervals. */
function AskedLine({ asked, readAt }: { asked: Asked; readAt: string }) {
  switch (asked.state) {
    case 'asked':
      return <p className="status">GitHub last asked at {whenOf(asked.at ?? '', readAt)}.</p>;
    case 'stale':
      return (
        <p className="status status--stale">GitHub last asked at {whenOf(asked.at ?? '', readAt)}, which is stale.</p>
      );
    case 'not_asked':
      return (
        <p className="status status--stale">
          {asked.since !== undefined
            ? `GitHub not asked: no pass since ${whenOf(asked.since, readAt)} succeeded.`
            : "GitHub not asked: Gas City's run history holds no pass."}
        </p>
      );
    case 'unwatched':
      return <p className="status">GitHub is not asked about this rig's pull requests.</p>;
    case 'unread':
      return <p className="status status--failed">When GitHub was last asked could not be read: {asked.error}.</p>;
  }
}

/** When the board on screen was read, and the latest read's failure beside
 *  it, then when GitHub was last asked as of that read. A failed read never
 *  draws an empty board: with no document read yet, the page shows the failure
 *  alone. */
function ReadStatus({ rig, state }: { rig: string; state: RigDocumentState }) {
  const last: RigResponse | undefined = state.last;
  if (last === undefined) {
    if (state.failure !== undefined) {
      return (
        <p className="status status--failed" role="alert">
          The {rig} board could not be read: {state.failure.message}
        </p>
      );
    }
    return <Note>Reading the {rig} board…</Note>;
  }
  return (
    <>
      {state.failure !== undefined ? (
        <p className="status status--failed" role="alert">
          The latest read failed at {timeOf(state.failure.at)}: {state.failure.message}. This is the board read at{' '}
          {timeOf(last.read_at)}.
        </p>
      ) : (
        <p className="status">Read at {timeOf(last.read_at)}.</p>
      )}
      <AskedLine asked={last.asked} readAt={last.read_at} />
    </>
  );
}
