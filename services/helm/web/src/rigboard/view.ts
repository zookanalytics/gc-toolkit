// What every part of the page shares: the document, the page's own view state
// (what is open, which kind of need each Needs you view shows alone, what
// search holds, which bead id control just copied), and the moves a row can
// make. The document decides every group, signal, count, need, kind and order;
// the view decides only what is folded and what is shown.

import { createContext, useContext } from 'react';
import type { ActuateError, ActuateResult } from '../actuate/client';
import type { Counts, Document, Group, NeedKind, Row } from './document.gen';

/** Where a write the page sent stands: an engage's or an accept's. */
export type WriteAnswer =
  | { phase: 'running' }
  | { phase: 'done'; result: ActuateResult }
  | { phase: 'failed'; error: ActuateError };

/** One entry in the side panel, where the design draws its terminal: an
 *  engage's answer, an accept's, or Discuss's form, for one bead. click is the
 *  number of the click that made the entry or last updated it, so a write's
 *  answer lands only in the entry its own click made. */
export type PanelEntry =
  | { kind: 'engage'; bead: string; title: string; click: number; answer: WriteAnswer }
  | { kind: 'accept'; bead: string; title: string; click: number; answer: WriteAnswer }
  | { kind: 'discuss'; bead: string; title: string; click: number };

/** The side panel holds one entry for each kind on each bead, and a click on a
 *  row whose entry stands updates that entry. */
export function entryKey(entry: Pick<PanelEntry, 'kind' | 'bead'>): string {
  return `${entry.kind} ${entry.bead}`;
}

export interface View {
  doc: Document;
  /** Whether the part at key is open, def when the operator has not set it. */
  isOpen(key: string, def: boolean): boolean;
  /** Fold or unfold the part at key. */
  flip(key: string, def: boolean): void;
  /** Set several parts at once, as a count's click opens one view. */
  setOpen(parts: Record<string, boolean>): void;
  /** The kind of need the Needs you view at key shows alone, undefined while
   *  it shows every kind. */
  kindShown(key: string): NeedKind | undefined;
  /** Show one kind of need alone in the Needs you view at key, or every kind
   *  again when it shows that kind alone already. */
  showKind(key: string, kind: NeedKind): void;
  /** Copy an id to the clipboard for the bead id control whose key is from
   *  (useCopy, CopyButton). */
  copy(id: string, from: string): void;
  /** The key of the bead id control whose copy shows its success, for a
   *  moment once the clipboard has taken it. */
  copied: string | null;
  /** Fill search with an id, which lists the rows that match it. */
  show(id: string): void;
  /** Open Discuss's form for a bead in its entry in the side panel. */
  discuss(bead: string, title: string): void;
  /** Engage a bead, and show the answer in its entry in the side panel. */
  engage(bead: string, title: string): void;
  /** Accept the recommendation on a question, and show Accept's answer in its
   *  entry in the side panel. */
  accept(question: string, title: string): void;
}

export const ViewContext = createContext<View | null>(null);

export function useView(): View {
  const v = useContext(ViewContext);
  if (v === null) throw new Error('helm: a row rendered outside the board');
  return v;
}

/** The depth step, in pixels: each level under a row sits this much further in. */
export const STEP = 20;

/** The look of each group, which inks a row's signal: its ink and its dot. */
export const GROUP_LOOK: Record<Group, { ink: string; fill: string; ring: string }> = {
  'Waiting on you': { ink: '#8A5300', fill: '#D98A00', ring: '#D98A00' },
  Queued: { ink: '#1F5FBF', fill: '#2F6FDE', ring: '#2F6FDE' },
  'Not moving': { ink: '#55606B', fill: 'transparent', ring: '#7A838C' },
  Closed: { ink: '#1E7A4C', fill: '#2E9B63', ring: '#2E9B63' },
};

/** The parts of a container a count opens: its Needs you, its Work queue, the
 *  work nobody scheduled at the queue's foot, and its closed work. */
export type Part = 'needs' | 'queue' | 'not_scheduled' | 'closed';

/** A container's counts in the order its line reads them, each with its words
 *  and the look of the group its rows read in. Needs leads, a count that
 *  reaches zero as the operator acts. */
export const COUNTS: { part: Part; count: keyof Counts; one: string; many: string; look: Group }[] = [
  { part: 'needs', count: 'needs', one: 'needs you', many: 'need you', look: 'Waiting on you' },
  { part: 'queue', count: 'queue', one: 'in the queue', many: 'in the queue', look: 'Queued' },
  { part: 'not_scheduled', count: 'not_scheduled', one: 'not scheduled', many: 'not scheduled', look: 'Not moving' },
  { part: 'closed', count: 'closed', one: 'closed', many: 'closed', look: 'Closed' },
];

/** What a Needs you view's count of one kind of need reads, beside the
 *  number. */
export const NEED_WORDS: Record<NeedKind, { one: string; many: string }> = {
  'Pull request needs review': { one: 'pull request needs review', many: 'pull requests need review' },
  'Pull request needs attention': { one: 'pull request needs attention', many: 'pull requests need attention' },
  Question: { one: 'question', many: 'questions' },
  'Conversation waits for you': { one: 'conversation waiting for you', many: 'conversations waiting for you' },
  'In conversation': { one: 'in conversation', many: 'in conversation' },
  Ruling: { one: 'ruling', many: 'rulings' },
  'Human-needed': { one: 'human-needed', many: 'human-needed' },
  'Assigned to you': { one: 'assigned to you', many: 'assigned to you' },
};

export const INK = '#1B1F23';
export const MUTE = '#55606B';
export const AMBER = '#8A5300';

/** The ink of a row's signal: its group's, and muted for a row no group holds. */
export function signalInk(row: Row): string {
  return row.group !== undefined ? GROUP_LOOK[row.group].ink : MUTE;
}

/** Each epic's hue on the Epics page, by its place in the list. */
export const EPIC_HUES: { hue: string; tint: string }[] = [
  { hue: '#6F6AA8', tint: '#EFEEF8' },
  { hue: '#4E8C8C', tint: '#E8F3F3' },
  { hue: '#A8708F', tint: '#F8EDF3' },
];
