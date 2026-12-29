"""Count a city's Claude compactions and whether any restarted its session.

Usage: python3 -I compaction-census.py <projects dir> <city path> <since YYYY-MM-DD>

<projects dir> is Claude Code's transcript directory (~/.claude/projects), and
<city path> the city's root. Each transcript whose folder names a path under
the city, modified since <since>, is read. A compaction is a record of type
"system" and subtype "compact_boundary" stamped since <since>. For each one the
script checks whether an assistant turn follows it in the same transcript, and
for each one with none, whether a new transcript starts in the same folder
within ten minutes of it.
"""

import datetime
import glob
import json
import os
import sys

# The pack's Claude agents, by the word each one's work dir carries.
AGENTS = ("converse-claude-fable", "converse-claude-opus", "polecats", "refinery", "witness", "mechanik", "mayor", "proactive", "-po")


def records(path):
    with open(path, "rb") as fh:
        for line in fh:
            try:
                yield json.loads(line)
            except ValueError:
                yield {}


def when(stamp):
    return datetime.datetime.strptime(stamp[:19], "%Y-%m-%dT%H:%M:%S")


def first_stamp(path):
    for r in records(path):
        if r.get("timestamp"):
            return r["timestamp"]
    return None


def main(projects, city, since):
    prefix = city.rstrip("/").replace("/", "-").replace(".", "-")
    cutoff = datetime.datetime.strptime(since, "%Y-%m-%d").timestamp()
    rows = []
    for folder in sorted(os.listdir(projects)):
        if not folder.startswith(prefix):
            continue
        for path in glob.glob(os.path.join(projects, folder, "*.jsonl")):
            if os.path.getmtime(path) < cutoff:
                continue
            recs = list(records(path))
            for i, r in enumerate(recs):
                if r.get("type") != "system" or r.get("subtype") != "compact_boundary":
                    continue
                stamp = r.get("timestamp", "")
                if stamp < since:
                    continue
                after = recs[i + 1:]
                rows.append({
                    "folder": folder,
                    "path": path,
                    "stamp": stamp,
                    "trigger": (r.get("compactMetadata") or {}).get("trigger"),
                    "continued": any(a.get("type") == "assistant" for a in after),
                    "startup": any((a.get("attachment") or {}).get("hookName", "").startswith("SessionStart:startup") for a in after),
                })
    restarted = 0
    for row in rows:
        if row["continued"]:
            continue
        for other in glob.glob(os.path.join(projects, row["folder"], "*.jsonl")):
            if other == row["path"]:
                continue
            stamp = first_stamp(other)
            if stamp and 0 <= (when(stamp) - when(row["stamp"])).total_seconds() <= 600:
                restarted += 1
                break
    triggers, agents = {}, {}
    for row in rows:
        triggers[row["trigger"]] = triggers.get(row["trigger"], 0) + 1
        agent = next((a for a in AGENTS if a in row["folder"]), "other")
        agents[agent] = agents.get(agent, 0) + 1
    print(f"compactions since {since}: {len(rows)} in {len({r['path'] for r in rows})} transcripts, by trigger {triggers}")
    print(f"by the agent the folder names: {agents}")
    print(f"continued in the same transcript: {sum(r['continued'] for r in rows)}")
    print(f"no turn after, followed by a new transcript within 10 minutes: {restarted} of {sum(not r['continued'] for r in rows)}")
    print(f"SessionStart:startup recorded after a boundary: {sum(r['startup'] for r in rows)}")


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    main(*sys.argv[1:])
