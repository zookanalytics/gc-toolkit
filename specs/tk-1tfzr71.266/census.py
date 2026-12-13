#!/usr/bin/env python3
"""Census of what a bead's notes hold, for the design in design.md beside it.

Read-only against the rig's bead store. It takes the beads that conversations
were about (the `tracks` targets of every issue carrying `gc.handback_at` in the
window), rebuilds each write to their notes from bd's event rows, names the
role of the session that made it, sorts each write into a class, and reports:

- the share of today's notes text in each class, and which roles wrote it;
- what each subject's description and notes would weigh if only the classes
  the design keeps in the notes were there, beside what they weigh today;
- every line in a class that leaves the notes which reads like a ruling, in
  ruling-lines.json, for the audit the proof asks for;
- how often two different writers appended to one bead close together, and how
  many writes did anything but append;
- how many rulings of twelve characters or more the sign-off wrote into the
  subjects' gates, and for how many of those the subject's description or
  notes hold the ruling's first 60 characters;
- with --comments, each block of the subjects' comments that reads like a
  ruling and holds a line the subject's description and notes do not hold
  whole, in comment-ruling-blocks.json, for the audit the proof asks for.

Run it with the store reachable through `gc bd`:

    python3 -I census.py --out <dir> [--since 2026-11-01] [--until <UTC time>]
                         [--written-after <UTC time>] [--rig gc-toolkit] [--comments]

--written-after judges only what was written after that time, such as the
build's landing: the writes in the class report and the ruling-line scan, the
comments, and every ruling the sign-off recorded, on a gate it answered or on
its conversation. It lists each such ruling whose lines the subject's
description and notes do not hold whole, in full, in rulings-outside.json.
The sizes stay those of the whole notes.

Stored text holds raw control bytes, so the JSON is parsed here and not in jq.
A query that returns too much at once times out at the server's ten seconds, so
reads go in small batches.
"""

import argparse
import collections
import datetime
import itertools
import json
import os
import re
import statistics
import subprocess
import sys
import time

# --- classes -----------------------------------------------------------------

# A write's class comes from its first heading when it opens with one, else
# from its first line, else from the role that wrote it.
HEADED = [
    ("current-state", r"^(current state|takeaway \()"),
    ("ruling", r"^(ruling|ruled|rulings|decided|decision|the operator.s (ruling|direction|requirement|answer|decision|reply)|operator ruling|outcome of conversation|outcome\b|placed by the operator|placement|placed\b|epic review|epic checkpoint|what the operator (decided|ruled|said)|the operator ruled|answer from|answered)"),
    ("filing", r"^(folded in|filed by|disposition\b|declined\b)"),
    ("brief", r"^(first reaction|rework brief|close brief|proposed rework brief|brief update|rework order|work order|validation brief|dispatch|brief\b|rework to |rework \S+: forms|the brief|re-?dispatch)"),
    ("review-round", r"^(review run|review round|rework round|rule-and-repair|triage|review\b|round \d|repair\b|signoff|sign-off|verdict)"),
    ("overlap", r"^(overlap|cross-note|build clash|clash with|conflict with|overlaps)"),
    ("worker-step", r"^(plan\b|load-context|implement|implemented|self-review|submit|brought current|build plan|bring-current|preflight|workspace|progress|report\b|re-check|recheck|found\b|findings\b|evidence|resume|resumed|stage \d|unit \d|commit|landed|rework \S+ implemented|work log|what changed|what changes|step )"),
    ("notice", r"^intake \(first reaction"),
]
UNHEADED = [
    ("handoff", r"^(implemented:|done:)"),
    ("sitting-holding", r"^conversation \S+ (holding|held|holds)"),
    ("notice", r"^(deferred-dispatch:|deferred dispatch|merge_result|refinery:|landing:|landed |gate |human gate|patrol|finding |witness:|deacon:|\[order|stale-|orphan|reaped|requeued|re-?queued|auto-|claimed by|released|\[20\d\d-\d\d-\d\dt[0-9:z]*\] deacon-findings|triage-add:|rig-demo:"
     r"|accept dispatched |recommendation invalidated|answered by review run |branch ready: auto_push=false|(duplicate dispatch refused|closed before claim|(unreadable|parked|held) work bead)\b[^:]*run cancelled[^:]*: "
     r"|stopped bringing the branch current|yielded behind sibling |hand-back refused: |self-review loop of run \S+ exhausted its budget|branch-end: |branch \S+ is still on the git remote|\S+ has closed, and what came to wait on it"
     r"|\[20\d\d-\d\d-\d\dt[0-9:z]*\] (\S+: finding recurred |feedback-miner: ))"),
    ("filing", r"^(filed\b|folded in|folded\b|correction to|placed\b|re-?filed|carried from|split from|from tk-|moved from|superseded|duplicate of|re-?homed|disposition\b|declined at|(moot|benign) \(conversation |proposed by\b)"),
    ("worker-step", r"^(\[20\d\d-\d\d-\d\dt[^\]]*(polecat|self-review|submit|implement|load-context|preflight))"),
    ("overlap", r"^(\[20\d\d-\d\d-\d\dt[0-9:z]* from tk-|overlap|cross-note)"),
    ("ruling", r"^(ruling|ruled|the operator (ruled|said|answered|decided|asked|wants|approved|placed)|operator (ruling|answered|ruled)|placed by the operator|decision:|## decided|stated by the operator\b"
     r"|20\d\d-\d\d-\d\d: (the operator ruled that |resumed in conversation \S+ on the operator.s ruling))"),
    ("brief", r"^(rework brief|close brief|rework tk-\S+ \(|rework \(|did not close\b|upstream finding '|store-only exit: filed )"),
]
SITTING = ("converse",)
DECIDERS = {"po", "mayor", "mechanik"}
NOTICERS = {"deacon", "witness", "refinery", "gascity", "dog", "control-dispatcher"}

# The classes the design keeps in the notes (design.md, section 2). Every other
# class goes to the comment thread, except the subject's copy of a sitting's
# holding line (sitting-holding), which is no longer written.
STAYS = {"ruling", "brief", "current-state", "filing", "placement", "filed-at-create", "notice", "handoff"}


def classify(text, role):
    t = text.strip()
    first = t.split("\n", 1)[0].strip()
    m = re.match(r"^#{1,4}\s+(.*)", first)
    if m:
        h = m.group(1).strip().lower()
        for name, pat in HEADED:
            if re.search(pat, h):
                return name
    else:
        fl = first.lower()
        for name, pat in UNHEADED:
            if re.search(pat, fl):
                return name
    if role == "create":
        return "filed-at-create"
    if role.startswith(SITTING):
        return "sitting-log"
    if role in DECIDERS:
        return "placement"
    if role in NOTICERS or role.startswith("order:"):
        return "notice"
    return "worker-log"


RULING = re.compile(
    r"(\bthe operator\b[^.\n]{0,80}\b(ruled|rules|said|says|answered|asked|approved|decided|chose|wants|wanted|placed|gave|confirmed|agreed|accepted|rejected|declined|directed|told)\b"
    r"|\boperator(?:'s)? (ruling|answer|decision|direction|words)\b|\bruled\b|\bruling\b|yes as recommended|\btheir words\b)",
    re.I,
)
HEADING = re.compile(r"^ {0,3}#{1,6}\s")


def norm(s):
    return re.sub(r"\s+", " ", s).strip().lower()


def whole_lines(s):
    """A text's lines that are not blank, normalized and joined with a newline
    at each end, so that `whole_lines(a) in whole_lines(b)` when b holds a's
    lines as a run of whole lines of its own."""
    return "\n" + "\n".join(norm(ln) for ln in s.split("\n") if ln.strip()) + "\n"


def blocks(text):
    """A comment's paragraphs, each with the headings above it. A heading stays
    above every paragraph after it until a heading of its level or a higher
    one, and a heading with no paragraph under it is a block of its own."""
    out, heads, para, bare = [], [], [], False
    for ln in text.split("\n") + [""]:
        heading = HEADING.match(ln)
        if (heading or not ln.strip()) and para:
            out.append([h for _, h in heads] + para)
            para, bare = [], False
        if heading:
            level = len(ln.split()[0])
            if bare and heads[-1][0] >= level:
                out.append([h for _, h in heads])
            heads = [(n, h) for n, h in heads if n < level] + [(level, ln)]
            bare = True
        elif ln.strip():
            para.append(ln)
    if bare:
        out.append([h for _, h in heads])
    return out


def unread(text, read):
    """The blocks of a comment that read like a ruling and hold a line `read`
    does not hold whole. A heading is checked only when no paragraph stands
    under it, so a heading the notes share does not stand for the decision
    under it."""
    out, have = [], whole_lines(read)
    for b in blocks(text):
        if not any(RULING.search(ln) for ln in b):
            continue
        body = [ln for ln in b if not HEADING.match(ln)] or b
        if any(whole_lines(ln) not in have for ln in body):
            out.append("\n".join(b))
    return out


# --- store reads -------------------------------------------------------------


def sql(rig, query):
    last = None
    for _ in range(4):
        p = subprocess.run(["gc", "bd", "--rig", rig, "sql", "--json", query], capture_output=True, text=True)
        try:
            d = json.loads(p.stdout)
        except ValueError:
            d = {"error": (p.stdout + p.stderr)[:300]}
        if isinstance(d, list):
            return d
        last = d
        time.sleep(2)
    sys.exit(f"census: query failed: {last}")


def quoted(ids):
    return ",".join("'%s'" % i.replace("'", "") for i in ids)


def batched(rig, ids, n, make):
    out = []
    ids = list(ids)
    for i in range(0, len(ids), n):
        out.extend(sql(rig, make(quoted(ids[i : i + n]))))
    return out


def gc_json(*args):
    p = subprocess.run(["gc", *args], capture_output=True, text=True)
    try:
        return json.loads(p.stdout)
    except ValueError:
        sys.exit(f"census: gc {' '.join(args)} failed: {(p.stdout + p.stderr)[:300]}")


def roles():
    d = gc_json("session", "list", "--state", "all", "--json")
    rows = d if isinstance(d, list) else d.get("sessions", [])
    out = {}
    for r in rows:
        t = (r.get("template") or "").split("/")[-1].replace("gc-toolkit.", "")
        for k in ("id", "alias", "agent_name", "name", "session_name"):
            if r.get(k):
                out.setdefault(r[k], t)
    return out


def bead_ids():
    """A bead id in any of the city's stores, whose prefixes `gc rig list` gives."""
    pre = [re.escape(r["prefix"]) for r in gc_json("rig", "list", "--json").get("rigs", []) if r.get("prefix")]
    return re.compile(r"^(%s)-[a-z0-9]+(\.\d+)*$" % "|".join(pre))


def role_of(actor, known, bead_id):
    a = actor or "?"
    r = known.get(a) or (a if a.startswith("order:") else a.split("/")[-1].replace("gc-toolkit.", ""))
    if r.startswith("converse") or bead_id.match(r):
        return "converse"  # a sitting's session is named for its conversation, in any rig
    if re.match(r"^[a-z0-9]+-wisp-", r):
        return "pool?"  # a pool session the session list no longer holds
    return r


# --- rebuilding the writes -----------------------------------------------------


def notes_of(e):
    try:
        return json.loads(e["new_value"]).get("notes")
    except (ValueError, TypeError, AttributeError):
        return None


def ordered(events, base, final):
    """Events in one second come back in no set order. Within each such group,
    take the order whose chain ends at the stored text, when there is one, with
    the fewest writes that do not extend the text before them."""
    events = [e for e in events if notes_of(e) is not None]
    groups = [list(g) for _, g in itertools.groupby(events, key=lambda e: e["created_at"])]
    out, prev = [], base
    for gi, g in enumerate(groups):
        best = None
        for p in itertools.permutations(g) if len(g) <= 6 else [g]:
            pv, cuts = prev, 0
            for e in p:
                nv = notes_of(e)
                cuts += 0 if nv.startswith(pv) else 1
                pv = nv
            last = gi == len(groups) - 1
            score = (0 if (not last or final is None or pv == final) else 1, cuts)
            if best is None or score < best[0]:
                best = (score, p, pv)
        out.extend(best[1])
        prev = best[2]
    return out


def rebuild(subject, events, base, role, later):
    """Spans of the notes as they stood at --until, each with the write that
    left it there. A subject written to since --until no longer has that text
    in the store, so its text is where its ordered writes before then end."""
    final = None if later else (subject.get("notes") or "")
    prev = base
    spans = [] if not base else [{"s": 0, "e": len(base), "role": "create", "at": "", "actor": ""}]
    cuts = 0
    for e in ordered(events, base, final):
        nv = notes_of(e)
        if nv.startswith(prev):
            if len(nv) > len(prev):
                spans.append({"s": len(prev), "e": len(nv), "role": role(e["actor"]), "at": e["created_at"], "actor": e["actor"]})
        else:
            cuts += 1
            i = 0
            while i < min(len(nv), len(prev)) and nv[i] == prev[i]:
                i += 1
            spans = [dict(sp, e=min(sp["e"], i)) for sp in spans if sp["s"] < i]
            if len(nv) > i:
                spans.append({"s": i, "e": len(nv), "role": role(e["actor"]), "at": e["created_at"], "actor": e["actor"]})
        prev = nv
    if later:
        final = subject["notes"] = prev
    if prev != final:
        return None, cuts
    for sp in spans:
        sp["text"] = final[sp["s"] : sp["e"]].lstrip("\n")
        sp["cls"] = classify(sp["text"], sp["role"])
    return spans, cuts


# --- report --------------------------------------------------------------------


def pct(a, p):
    a = sorted(a)
    return a[min(len(a) - 1, int(round(p / 100 * (len(a) - 1))))]


def sizes(name, a):
    if not a:
        return f"{name:28s} no subjects"
    return (
        f"{name:28s} median {statistics.median(a):7.0f}  p75 {pct(a, 75):6d}  p90 {pct(a, 90):6d}"
        f"  largest {max(a):6d}  over 20k {sum(1 for x in a if x > 20000):3d}  over 40k {sum(1 for x in a if x > 40000):3d}"
    )


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--since", default="2026-11-01")
    ap.add_argument("--until", default=datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"))
    ap.add_argument("--rig", default="gc-toolkit")
    ap.add_argument("--written-after", default="")
    ap.add_argument("--comments", action="store_true")
    a = ap.parse_args()
    os.makedirs(a.out, exist_ok=True)

    hb = "JSON_UNQUOTE(JSON_EXTRACT(i.metadata, '$.\"gc.handback_at\"'))"
    convs = sql(a.rig, f"select i.id as conv, d.depends_on_issue_id as subject from issues i join dependencies d on d.issue_id = i.id and d.type = 'tracks' where {hb} is not null and {hb} >= '{a.since}' and {hb} <= '{a.until}'")
    ids = sorted({c["subject"] for c in convs if c.get("subject")})
    subjects = {r["id"]: r for r in batched(a.rig, ids, 40, lambda q: f"select id, status, description, notes from issues where id in ({q})")}
    events = batched(a.rig, ids, 8, lambda q: f"select id as ev, issue_id, actor, created_at, new_value from events where issue_id in ({q}) and new_value like '%\"notes\"%' order by issue_id, created_at")
    by, later = collections.defaultdict(list), set()
    for e in events:
        if e["created_at"] <= a.until:
            by[e["issue_id"]].append(e)
        else:
            later.add(e["issue_id"])
    # The notes before a subject's first write are the old value of the write
    # that starts its earliest second: the one whose old value no other write
    # in that second left behind.
    firsts = {}
    for i, es in by.items():
        es = [e for e in es if notes_of(e) is not None]
        firsts.update({e["ev"]: i for e in es if e["created_at"] == es[0]["created_at"]})
    olds = collections.defaultdict(dict)
    for r in batched(a.rig, firsts, 10, lambda q: f"select id, old_value from events where id in ({q})"):
        try:
            olds[firsts[r["id"]]][r["id"]] = json.loads(r["old_value"]).get("notes") or ""
        except (ValueError, TypeError, AttributeError):
            olds[firsts[r["id"]]][r["id"]] = ""
    base = {i: "" for i in ids}
    for i, old in olds.items():
        left = {notes_of(e) for e in by[i] if e["ev"] in old}
        base[i] = min([v for v in old.values() if v not in left] or list(old.values()), key=len)
    known, bead_id = roles(), bead_ids()
    role = lambda actor: role_of(actor, known, bead_id)

    spans, cuts, unrebuilt = [], 0, []
    for i in ids:
        if i not in subjects:
            continue
        sp, c = rebuild(subjects[i], by.get(i, []), base[i], role, i in later)
        cuts += c
        if sp is None:
            unrebuilt.append(i)  # an event is missing, so the writes do not end at the stored text
            continue
        for s in sp:
            s["issue"] = i
        spans.extend(sp)
    kept = [i for i in ids if i in subjects and i not in unrebuilt]

    print(f"subjects {len(kept)} of {len(ids)} rebuilt ({len(convs)} conversation links, until {a.until}); writes {len(spans)}; writes that did not append {cuts}")
    judged = [s for s in spans if s["at"] > a.written_after] if a.written_after else spans
    if a.written_after:
        print(f"judging the {len(judged)} writes made after {a.written_after}")
    tot, cnt = collections.Counter(), collections.Counter()
    byrole = collections.defaultdict(collections.Counter)
    for s in judged:
        n = s["e"] - s["s"]
        tot[s["cls"]] += n
        cnt[s["cls"]] += 1
        byrole[s["cls"]][s["role"]] += n
    allc = sum(tot.values())
    print(f"\nnotes text by class ({allc} characters; S = stays in the notes under the design)")
    for c, n in tot.most_common():
        who = ", ".join(f"{r} {100 * v / n:.0f}%" for r, v in byrole[c].most_common(3))
        print(f"  {'S' if c in STAYS else ' '} {100 * n / allc:5.1f}%  {n:8d}  writes {cnt[c]:5d}  {c:16s} by {who}")

    # A sitting's write often holds the operator's words inside its own
    # account, so the upper bound keeps each such write whole.
    stay, upper = collections.Counter(), collections.Counter()
    for s in spans:
        n = s["e"] - s["s"]
        if s["cls"] in STAYS:
            stay[s["issue"]] += n
            upper[s["issue"]] += n
        elif s["cls"] == "sitting-log" and RULING.search(s["text"]):
            upper[s["issue"]] += n
    d = {i: len(subjects[i].get("description") or "") for i in kept}
    n = {i: len(subjects[i].get("notes") or "") for i in kept}
    print("\nsizes per subject, in characters")
    print("  " + sizes("description and notes today", [d[i] + n[i] for i in kept]))
    print("  " + sizes("under the design", [d[i] + stay[i] for i in kept]))
    print("  " + sizes("  with sittings' rulings", [d[i] + upper[i] for i in kept]))
    print("  " + sizes("notes today", [n[i] for i in kept]))
    print("  " + sizes("notes under the design", [stay[i] for i in kept]))
    print("  " + sizes("  with sittings' rulings", [upper[i] for i in kept]))
    live = [i for i in kept if subjects[i]["status"] != "closed"]
    if live:
        print("  " + sizes(f"today, the {len(live)} not closed", [d[i] + n[i] for i in live]))

    lines = []
    for s in judged:
        if s["cls"] in STAYS:
            continue
        for ln in s["text"].split("\n"):
            if RULING.search(ln):
                lines.append({"issue": s["issue"], "cls": s["cls"], "role": s["role"], "at": s["at"], "line": ln[:500]})
    json.dump(lines, open(os.path.join(a.out, "ruling-lines.json"), "w"), indent=1)
    rl = collections.Counter((x["cls"], x["role"]) for x in lines)
    print(f"\nlines that read like a ruling in classes that leave the notes: {len(lines)} (ruling-lines.json)")
    for (c, r), v in rl.most_common(12):
        print(f"  {v:5d}  {c} by {r}")

    when = lambda x: datetime.datetime.strptime(x, "%Y-%m-%dT%H:%M:%SZ")
    per = collections.defaultdict(list)
    for s in spans:
        if s["at"]:
            per[s["issue"]].append(s)
    print("\nconsecutive appends to one bead by two different writers")
    for w in (60, 300, 1800):
        pairs, beads = 0, set()
        for i, ss in per.items():
            ss.sort(key=lambda s: s["at"])
            for x, y in zip(ss, ss[1:]):
                if x["actor"] != y["actor"] and (when(y["at"]) - when(x["at"])).total_seconds() <= w:
                    pairs += 1
                    beads.add(i)
        print(f"  within {w:5d} s: {pairs:4d}, on {len(beads)} beads")

    # converse-signoff.sh answers each gate it settles with `ruled: <ruling>`,
    # and records each ruling on its conversation as `Ruled: <ruling>`, gate or
    # no gate.
    gates = batched(a.rig, kept, 20, lambda q: f"select d.issue_id as subject, g.id as gate, g.close_reason as answer, g.closed_at from dependencies d join issues g on g.id = d.depends_on_issue_id and g.issue_type = 'gate' where d.issue_id in ({q}) and d.type = 'blocks'")
    text = {i: (subjects[i].get("description") or "") + "\n" + (subjects[i].get("notes") or "") for i in kept}
    mark, said = "ruled: ", "Ruled: "
    ruled = [g for g in gates if (g.get("answer") or "").startswith(mark) and (g.get("closed_at") or "") <= a.until]
    sample = [g for g in ruled if len(g["answer"]) - len(mark) >= 12]
    seen = sum(1 for g in sample if g["answer"][len(mark) :][:60] in text[g["subject"]])
    print(f"\ngates answered `{mark}` with a ruling of 12 characters or more: {len(sample)}, on {len({g['subject'] for g in sample})} subjects")
    print(f"  the ruling's first 60 characters in the subject's description or notes: {seen}")
    if a.written_after:
        late = [(g["subject"], g["gate"], g["closed_at"], g["answer"][len(mark) :]) for g in ruled if (g.get("closed_at") or "") > a.written_after]
        of = collections.defaultdict(set)
        for c in convs:
            if c.get("subject") in text:
                of[c["conv"]].add(c["subject"])
        signed = batched(a.rig, sorted(of), 20, lambda q: f"select issue_id, text, created_at from comments where issue_id in ({q}) and text like '{said}%' and created_at <= '{a.until}'")
        late += [(s, c["issue_id"], c["created_at"], c["text"][len(said) :]) for c in signed if c["created_at"] > a.written_after and (c.get("text") or "").startswith(said) for s in sorted(of[c["issue_id"]])]
        outside = {}
        for issue, on, at, ruling in late:
            if whole_lines(ruling) not in whole_lines(text[issue]):
                outside.setdefault((issue, norm(ruling)), {"issue": issue, "at": at, "on": [], "ruling": ruling})["on"].append(on)
        json.dump(list(outside.values()), open(os.path.join(a.out, "rulings-outside.json"), "w"), indent=1)
        print(f"  rulings the sign-off recorded after {a.written_after}, on a gate or its conversation: {len(late)}; not held whole in the description or notes: {len(outside)} (rulings-outside.json)")

    if a.comments:
        rows = batched(a.rig, kept, 20, lambda q: f"select issue_id, author, text, created_at from comments where issue_id in ({q}) and created_at <= '{a.until}'")
        rows = [c for c in rows if c["created_at"] > a.written_after] if a.written_after else rows
        outside = []
        for c in rows:
            for b in unread(c.get("text") or "", text[c["issue_id"]]):
                outside.append({"issue": c["issue_id"], "author": c["author"], "at": c["created_at"], "block": b})
        json.dump(outside, open(os.path.join(a.out, "comment-ruling-blocks.json"), "w"), indent=1)
        print(f"\ncomments {len(rows)}; blocks that read like a ruling and hold a line the description and notes do not hold whole: {len(outside)} (comment-ruling-blocks.json)")
    if unrebuilt:
        print(f"\nnot rebuilt, an event is missing: {' '.join(unrebuilt)}")


if __name__ == "__main__":
    main()
