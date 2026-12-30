// The side panel, where the design draws its terminal. The page mounts no
// terminal: the panel lists its entries newest first (view.ts PanelEntry), and
// an entry shows what Start the conversation or Rejoin the conversation
// answered, with the command to run and a copy control, what Accept answered,
// or Discuss's form for filing a conversation on its bead.

import { useEffect, useId, useRef } from 'react';
import { attachCommand } from '../actuate/client';
import { OpenConversation } from '../open/OpenConversation';
import { CopyButton } from './CopyButton';
import { useCopy } from './useCopy';
import { entryKey, type PanelEntry, type WriteAnswer } from './view';

// What the operator should do next, per failure reason. Absent where the
// service's own sentence already names the move: `verb_failed` is the engage
// tool's own refusal, and its sentence is the whole story.
const NEXT_MOVE: Record<string, string> = {
  invalid_bead: 'This row does not carry an id the board can act on. It is a board bug, not a bad click.',
  forbidden:
    'The board refused a write that did not come from its own page. Open the board directly rather than through another site.',
  busy: 'Wait for that to finish, then try again.',
  environment:
    'The city could not be read, so nothing was started. Check the data plane (gc doctor, then dolt) and try again.',
  timeout: 'The board stopped waiting; the sitting may still have started. Check the bead before retrying.',
  unavailable: 'This board cannot start a conversation: it was started without the write tool, or the service is unreachable.',
  usage: 'The board and the write tool disagree about the request. That is a bug here, not something to retry.',
  internal: 'The write tool failed in a way the board does not recognise. Retrying is unlikely to help.',
};

// What the operator should do next after a refused Accept, per failure reason,
// where it differs from an engage's. A refusal's sentence is Accept's own and
// says why nothing started, and the conversation is the way to discuss the
// question instead. Accept's exit 3 is a lock it could not take, whose sentence
// is the whole story.
const ACCEPT_NEXT_MOVE: Record<string, string | undefined> = {
  ...NEXT_MOVE,
  verb_failed: 'To discuss the question instead, Start the conversation on its row.',
  environment: undefined,
  timeout:
    'The board stopped waiting; Accept may still have answered the question and started its work. Check the bead before retrying.',
  unavailable: 'This board cannot accept: it was started without the write tool or gctk, or the service is unreachable.',
};

export function SidePanel({
  entries,
  onClose,
  onWrote,
}: {
  entries: PanelEntry[];
  /** Called with an entry's key (entryKey) when its Close is clicked. */
  onClose: (key: string) => void;
  /** Called once a write has landed, so the page reads its document again. */
  onWrote: () => void;
}) {
  return (
    <aside className="panel" aria-label="Side panel">
      {entries.map((entry) => {
        const key = entryKey(entry);
        return <Entry key={key} entry={entry} onClose={() => onClose(key)} onWrote={onWrote} />;
      })}
    </aside>
  );
}

const HEADING: Record<PanelEntry['kind'], string> = { engage: 'Conversation', accept: 'Accept', discuss: 'Discuss' };

function Entry({ entry, onClose, onWrote }: { entry: PanelEntry; onClose: () => void; onWrote: () => void }) {
  const id = useId();
  // Below about 1080px the panel sits after the whole board. Each click that
  // makes or updates an entry scrolls the entry into view, which moves the
  // page and the panel only where the entry is out of sight, and focus moves
  // into it. An answer that lands in an entry moves nothing.
  const section = useRef<HTMLElement>(null);
  useEffect(() => {
    const el = section.current;
    if (el === null) return;
    el.scrollIntoView({ block: 'nearest' });
    el.focus({ preventScroll: true });
  }, [entry.click]);
  return (
    <section ref={section} className="panel-entry" aria-labelledby={`${id}title ${id}sub`} tabIndex={-1}>
      <div className="panel-head">
        <span className="panel-titles">
          <span id={`${id}title`} className="panel-title">
            {HEADING[entry.kind]}
          </span>
          <span id={`${id}sub`} className="panel-sub" title={`${entry.bead} · ${entry.title}`}>
            {entry.bead} · {entry.title}
          </span>
        </span>
        <button type="button" className="panel-close" onClick={onClose}>
          Close
        </button>
      </div>
      <div className="panel-body">
        {entry.kind === 'engage' && <Engaged answer={entry.answer} />}
        {entry.kind === 'accept' && <Accepted answer={entry.answer} />}
        {entry.kind === 'discuss' && <OpenConversation beadId={entry.bead} onFiled={onWrote} />}
      </div>
    </section>
  );
}

function Engaged({ answer }: { answer: WriteAnswer }) {
  switch (answer.phase) {
    case 'running':
      return <p className="panel-dim">Starting the conversation…</p>;
    case 'failed':
      return (
        <div role="alert">
          <p className="panel-error">{answer.error.message}</p>
          {NEXT_MOVE[answer.error.reason] !== undefined && <p className="panel-dim">{NEXT_MOVE[answer.error.reason]}</p>}
        </div>
      );
    case 'done': {
      const message = answer.result.message;
      return (
        <div role="status">
          {message === '' ? (
            <p className="panel-line">The conversation was engaged.</p>
          ) : (
            message.split('\n').map((line, i) => {
              const command = attachCommand(line);
              return command === null ? (
                <p key={i} className="panel-line">
                  {line}
                </p>
              ) : (
                <Command key={i} command={command} />
              );
            })
          )}
          <p className="panel-dim">
            The sitting runs in the city, and this page attaches nothing: run the command in a terminal to join it.
          </p>
        </div>
      );
    }
  }
}

/** What Accept answered: what was accepted and what started, then each line
 *  it said as it went, or why nothing started. */
function Accepted({ answer }: { answer: WriteAnswer }) {
  switch (answer.phase) {
    case 'running':
      return <p className="panel-dim">Accepting the recommendation…</p>;
    case 'failed': {
      const next = ACCEPT_NEXT_MOVE[answer.error.reason];
      return (
        <div role="alert">
          <p className="panel-error">{answer.error.message}</p>
          {next !== undefined && <p className="panel-dim">{next}</p>}
        </div>
      );
    }
    case 'done': {
      const message = answer.result.message;
      return (
        <div role="status">
          {message === '' ? (
            <p className="panel-line">The recommendation was accepted.</p>
          ) : (
            message.split('\n').map((line, i) => (
              <p key={i} className="panel-line">
                {line}
              </p>
            ))
          )}
        </div>
      );
    }
  }
}

/** The command to run, with a control that copies it. */
function Command({ command }: { command: string }) {
  const [copied, copy] = useCopy();
  return (
    <div className="command">
      <span className="panel-dim">attach:</span>
      <code>{command}</code>
      <CopyButton className="panel-copy" text={command} label="Copy" done="Copied" copied={copied} copy={copy} />
    </div>
  );
}
