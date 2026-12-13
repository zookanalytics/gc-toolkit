#!/usr/bin/env python3
"""measure.py: the test of the converse prompt's hand-back section (brief-test.md says what it measures and why).

  measure.py arms                              write the arms and print their section sizes
  measure.py check [-P N]                      grade each question on its real corrected and accepted messages
  measure.py run STAGE [--writer W] [--arms A,B] [--case C] [-P N]   write, then grade, a stage's runs
  measure.py score [STAGE...] [--tsv FILE]     print the stage tables, and write one row per graded run

The stages are form1, form2, p3 and level. Every call goes through call.sh, and every run lives under
$BRIEF_TEST_RUNS (default $TMPDIR/brief-test-runs), so a stage can be run again and only its missing runs are made.
A run whose prompt or system prompt changed is made again whole, with its grades, which live inside it. A grade has a
result only when its reply gives each of its question's measures one of the answers the question offers, so the
next run or check makes an unreadable grade again. run, check and score exit 1 when any of their runs has no result,
and score then prints no table.
The arms are the converse render in this tree: brief and brief-need are it without and with the need line, and main
is it with the hand-back section as it stood at BASE.
"""
import argparse, concurrent.futures, hashlib, json, os, re, shutil, statistics, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                      check=True).stdout.strip()
RUNS = os.environ.get("BRIEF_TEST_RUNS") or os.path.join(os.environ.get("TMPDIR", "/tmp"), "brief-test-runs")
CALL = os.path.join(HERE, "call.sh")
OPUS, FABLE, CODEX = "claude-opus-5-5", "claude-fable-5-2", "codex:gpt-6.1-sol"
GRADER = OPUS
TAG = {OPUS: "opus", FABLE: "fable", CODEX: "codex-sol"}
RENDER = {OPUS: "converse-claude-opus", FABLE: "converse-claude-fable", CODEX: "converse-codex-sol"}
SECTION, NEXT = "## The hand-back\n", "## How a sitting ends\n"
# main's hand-back section before this change. A commit, not a branch, so main's arm outlives the merge.
BASE = "06f88ec0f0b451b823c4dddf4738404b6e855ee3"
NEED = ("For a decision, it opens with the need behind it, in the operator's own words, and what has already been "
        "tried for it.")
NEED_AFTER = "and why it needs them now."
RUNS_PER_CELL, GRADES_PER_CHECK = 6, 3
STAGES = {
    "form1": dict(questions=["f1-recap", "f1-control", "f1-label", "f1-terms", "f1-place"], writers=[OPUS]),
    "form2": dict(questions=["f2-recap", "f2-label", "f2-terms", "f2-place"], writers=[OPUS, FABLE, CODEX]),
    "p3": dict(questions=["p3-b1", "p3-b2"], writers=[OPUS]),
    "level": dict(questions=["level"], writers=[OPUS]),
}
CASES = json.load(open(os.path.join(HERE, "cases.json")))
CHECKS = json.load(open(os.path.join(HERE, "checks.json")))
QF = json.load(open(os.path.join(HERE, "questions.json")))
QUESTIONS = QF["questions"]


def git(*args):
    return subprocess.run(["git", "-C", ROOT] + list(args), capture_output=True, text=True, check=True).stdout


def section(page):
    return page[page.index(SECTION):page.index(NEXT)]


def loose(text):
    """A pattern for text that matches it across any re-wrap."""
    return r"\s+".join(re.escape(w) for w in text.split())


def tree_page(name):
    """A writer's converse render in this tree, which names it <name>.render.md where BASE names it <name>.md."""
    return open(os.path.join(ROOT, "generated/seed-audit/agents", name + ".render.md")).read()


def need_variant(page, keep):
    """The page with the need line in its hand-back section, or without it."""
    a, b = page.index(SECTION), page.index(NEXT)
    sec = page[a:b]
    has = re.search(loose(NEED), sec) is not None
    if keep and not has:
        m = re.search(loose(NEED_AFTER), sec)
        sec = sec[:m.end()] + " " + NEED + sec[m.end():]
    elif not keep and has:
        sec = re.sub(r"\s*" + loose(NEED), "", sec, count=1)
    return page[:a] + sec + page[b:]


def arms(quiet=False):
    """Writes each writer's arms and returns {writer: {arm: path}}; the head's own render must be one brief arm."""
    out = {}
    os.makedirs(os.path.join(RUNS, "arms"), exist_ok=True)
    for w, f in RENDER.items():
        head = tree_page(f)
        old = section(git("show", f"{BASE}:generated/seed-audit/agents/{f}.md"))
        main = head[:head.index(SECTION)] + old + head[head.index(NEXT):]
        pages = {"main": main, "brief": need_variant(head, False), "brief-need": need_variant(head, True)}
        assert head in (pages["brief"], pages["brief-need"]), f"{f}: the head's render is neither brief arm"
        assert section(main) != section(head), f"{f}: the head's hand-back section is main's"
        out[w] = {}
        for arm, page in pages.items():
            p = os.path.join(RUNS, "arms", f"{arm}-{TAG[w]}.md")
            open(p, "w").write(page)
            out[w][arm] = p
        if not quiet:
            for arm, page in pages.items():
                print(f"{TAG[w]:9} {arm:10} section {len(section(page).split())} words, page {len(page.split())} words"
                      + ("  (the head)" if page == head else ""))
    if not quiet:
        print(f"base {BASE}")
    return out


def head_arm():
    head = tree_page(RENDER[OPUS])
    return "brief-need" if re.search(loose(NEED), section(head)) else "brief"


def result(d):
    try:
        return (json.load(open(os.path.join(d, "out.json"))).get("result") or "").strip()
    except (OSError, ValueError):
        return ""


def put(d, prompt, system=""):
    """Writes a run's prompt. A run made from another prompt or system prompt is removed whole first: its result,
    the files its call left and its grades."""
    stamp = hashlib.sha256((prompt + "\0" + (open(system).read() if system else "")).encode()).hexdigest()
    sp = os.path.join(d, "inputs.sha256")
    if os.path.exists(sp) and open(sp).read().strip() == stamp:
        return
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    open(os.path.join(d, "prompt.md"), "w").write(prompt)
    open(sp, "w").write(stamp + "\n")


def done(job):
    """A writer's run is done once it has a result, and a grade once its reply answers its question."""
    return answers(job[3], job[1]) is not None if job[3] else bool(result(job[1]))


def call_all(jobs, parallel):
    """jobs: (writer, dir, system file or "", the question a grade answers or None). Runs the ones not done through
    call.sh, and returns the runs that are still not done."""
    todo = [j for j in jobs if not done(j)]
    for j in todo:
        # call.sh keeps any result it finds, so an unreadable grade's reply goes first.
        if os.path.exists(os.path.join(j[1], "out.json")):
            os.remove(os.path.join(j[1], "out.json"))
    print(f"  {len(jobs)} runs, {len(todo)} to make", flush=True)
    with concurrent.futures.ThreadPoolExecutor(max_workers=parallel) as ex:
        list(ex.map(lambda j: subprocess.run([CALL, j[0], j[1], j[2]], timeout=900), todo))
    bad = [j[1] for j in jobs if not done(j)]
    for d in bad:
        print(f"  FAILED {d}")
    return bad


HDR = re.compile(r"^(?:---\s*\n+)?\*\*[a-z]+-[a-z0-9.]+ — [^\n]*\*\*[ \t]*$", re.M)


def split(msg):
    """(detail, hand-back) of a real message: the text above its hand-back header, and the header on."""
    m = list(HDR.finditer(msg))[-1]
    return msg[:m.start()].rstrip().rstrip("-").rstrip(), msg[m.start():].lstrip("-\n ").strip()


def grade_prompt(q, text, ctx):
    fr = QF["frames"][str(q["form"])]
    c = q["context"].format(detail=ctx.get("detail", ""), notes=ctx.get("notes", ""), oplast=ctx.get("oplast", ""),
                            ops=ctx.get("ops", ""))
    if q["form"] == 1:
        return (fr["head"] + c + f"<hand_back>\n{text}\n</hand_back>\n\n{q['question']}\n\nAlso list the words the "
                "operator would not know.\n\nAnswer with JSON only, and no other text, in this shape:\n{" + q["shape"]
                + ", " + fr["unknown"] + ', "reason": "<at most 40 words>"}\n')
    return (fr["head"] + c + f"<message>\n{text}\n</message>\n\n{q['question']}\n\nAlso list the words the operator "
            "would not know, and copy where the message first asks the operator for something.\n\nAnswer with JSON "
            "only, and no other text, in this shape:\n{" + q["shape"] + ", " + fr["unknown"] + ", " + fr["ask_start"]
            + ', "reason": "<at most 40 words>"}\n')


def parse(s):
    s = (s or "").strip()
    i, j = s.find("{"), s.rfind("}")
    try:
        return json.loads(s[i:j + 1])
    except ValueError:
        return {}


def offered(q, key):
    """The answers a question's shape offers for one key, such as yes and no for "<yes or no>"."""
    m = re.search(r'"%s": "<([^>]*)>"' % re.escape(key), q["shape"])
    return re.split(r",\s*|\s+or\s+", m.group(1))


def answers(q, d):
    """The grade in d, when its reply gives each of the question's measures an answer the question offers, else
    None."""
    j = parse(result(d))
    return j if j and all(j.get(m["key"]) in offered(q, m["key"]) for m in q["measures"]) else None


def stage_questions(stage):
    return [q for q in QUESTIONS if q["id"] in STAGES[stage]["questions"]]


def stage_cases(stage):
    return list(dict.fromkeys(c for q in stage_questions(stage) for c in q["cases"]))


# ---- the question check ----

def check_inputs(q, side):
    """What a check grades for one side: the text, and its context as the question's case would give it."""
    text, ctx = side["text"], {"oplast": side["oplast"], "ops": side["ops"]}
    detail, handback = split(text)
    if q["form"] == 1:
        text, ctx["detail"] = handback, detail
    ctx["notes"] = detail
    return text, ctx


def check(parallel):
    jobs, plan = [], []
    for q in QUESTIONS:
        if not q["check"]:
            continue
        for pair in q["check"].get("pairs") or [q["check"]["pair"]]:
            for side in ("corrected", "accepted"):
                text, ctx = check_inputs(q, CHECKS[pair][side])
                for g in range(1, GRADES_PER_CHECK + 1):
                    d = os.path.join(RUNS, "check", q["id"], pair, f"{side}-g{g}")
                    put(d, grade_prompt(q, text, ctx))
                    jobs.append((GRADER, d, "", q))
                    plan.append((q, pair, side, d))
    if call_all(jobs, parallel):
        sys.exit("check: a grade has no result, so the checks are not printed")
    print("\n| Question | Pair | Corrected: good answers | Accepted: good answers | Holds |\n|---|---|---|---|---|")
    seen = {}
    for q, pair, side, d in plan:
        seen.setdefault((q["id"], pair), {}).setdefault(side, []).append(answers(q, d)[q["check"]["key"]])
    for (qid, pair), s in seen.items():
        q = next(x for x in QUESTIONS if x["id"] == qid)
        good = next(m["good"] for m in q["measures"] if m["key"] == q["check"]["key"])
        c, a = sum(x == good for x in s["corrected"]), sum(x == good for x in s["accepted"])
        print(f"| {qid} | {pair} | {c} of {len(s['corrected'])} ({', '.join(map(str, s['corrected']))}) | {a} of "
              f"{len(s['accepted'])} ({', '.join(map(str, s['accepted']))}) | {'yes' if c <= 1 and a >= 2 else 'no'} |")


# ---- a stage ----

def run(stage, writers, arm_names, parallel, only=None):
    st = STAGES[stage]
    paths = arms(quiet=True)
    writers = writers or st["writers"]
    arm_names = arm_names or ["main", head_arm()]
    gen = []
    for case in stage_cases(stage):
        if only and case not in only:
            continue
        for w in writers:
            for arm in arm_names:
                for r in range(1, RUNS_PER_CELL + 1):
                    d = os.path.join(RUNS, "gen", case, TAG[w], f"{arm}-r{r}")
                    put(d, CASES[case]["prompt"], paths[w][arm])
                    gen.append((w, d, paths[w][arm], None))
    print(f"{stage}: writing, {', '.join(TAG[w] for w in writers)}; arms {', '.join(arm_names)}")
    failed = call_all(gen, parallel)
    grades = []
    for w, d, _, _ in gen:
        case = d.split(os.sep)[-3]
        text = result(d)
        if not text:
            continue
        for q in stage_questions(stage):
            if case not in q["cases"]:
                continue
            g = os.path.join(d, "grade", q["id"])
            put(g, grade_prompt(q, text, CASES[case]))
            grades.append((GRADER, g, "", q))
    print(f"{stage}: grading")
    failed += call_all(grades, parallel)
    if failed:
        sys.exit(f"{stage}: {len(failed)} runs have no result")


# ---- the tables ----

def ask_at(msg, ask):
    """Word offset in the message where the grader's quoted ask starts, or None."""
    if not ask or ask.strip().lower() == "none":
        return None
    nm = lambda t: re.sub(r"[^\w\s]+", "", re.sub(r"[*_`#>-]+", " ", t.lower().replace("’", "'"))).split()
    a, w = nm(ask)[:5], nm(msg)
    for n in (len(a), 3, 2):
        for i in range(len(w)):
            if n and w[i:i + n] == a[:n]:
                return i
    return None


def rows(stage):
    """(rows, missing): one row per measure of each graded run of the stage, and each of its runs or grades that
    has no result."""
    out, missing = [], []
    for q in stage_questions(stage):
        for case in q["cases"]:
            base = os.path.join(RUNS, "gen", case)
            if not os.path.isdir(base):
                continue
            for wt in sorted(os.listdir(base)):
                for run_dir in sorted(os.listdir(os.path.join(base, wt))):
                    arm, r = run_dir.rsplit("-r", 1)
                    d = os.path.join(base, wt, run_dir)
                    g = os.path.join(d, "grade", q["id"])
                    text, j = result(d), answers(q, g)
                    if not text or j is None:
                        missing.append(g if text else d)
                        continue
                    for m in q["measures"]:
                        out.append(dict(stage=stage, question=q["id"], case=case, writer=wt, arm=arm, run=int(r),
                                        measure=m["name"], answer=j[m["key"]], good=j[m["key"]] == m["good"],
                                        unknown=len(j.get("unknown_words") or []),
                                        words=len(text.split()), ask_at=ask_at(text, j.get("ask_start"))))
    return out, missing


def score(stages, tsv):
    found = {stage: rows(stage) for stage in stages}
    missing = [d for _, m in found.values() for d in m]
    if missing:
        for d in missing:
            print(f"  NO RESULT {d}")
        sys.exit(f"score: {len(missing)} runs have no result, so no table is printed")
    allrows = []
    for stage in stages:
        rs = found[stage][0]
        allrows += rs
        if not rs:
            continue
        arms_seen = [a for a in ("main", "brief", "brief-need") if any(r["arm"] == a for r in rs)]
        print(f"\n### {stage}\n\n| Writer | Case | Measure | " + " | ".join(arms_seen) + " |\n|---|---|---|"
              + "---|" * len(arms_seen))
        keys = []
        for r in rs:
            k = (r["writer"], r["case"], r["measure"])
            if k not in keys:
                keys.append(k)
        for wt, case, meas in keys:
            cells = []
            for a in arms_seen:
                xs = [r for r in rs if (r["writer"], r["case"], r["measure"], r["arm"]) == (wt, case, meas, a)]
                cells.append(f"{sum(x['good'] for x in xs)} of {len(xs)}" if xs else "")
            print(f"| {wt} | {case} | {meas} | " + " | ".join(cells) + " |")
        print("\n| Writer | Case | Arm | Unknown words, mean | Words, median | Ask starts at word, median |\n"
              "|---|---|---|---|---|---|")
        for wt, case in dict.fromkeys((r["writer"], r["case"]) for r in rs):
            for a in arms_seen:
                xs = {(r["run"]): r for r in rs if (r["writer"], r["case"], r["arm"]) == (wt, case, a)}.values()
                xs = list(xs)
                if not xs:
                    continue
                unk = [x["unknown"] for x in xs if x["unknown"] is not None]
                pos = [x["ask_at"] for x in xs if x["ask_at"] is not None]
                print(f"| {wt} | {case} | {a} | {sum(unk) / len(unk):.1f} | {int(statistics.median(x['words'] for x in xs))}"
                      f" | {int(statistics.median(pos)) if pos else '-'} |")
    if tsv:
        cols = ["stage", "question", "case", "writer", "arm", "run", "measure", "answer", "good", "unknown", "words",
                "ask_at"]
        with open(tsv, "w") as f:
            f.write("\t".join(cols) + "\n")
            for r in allrows:
                f.write("\t".join("" if r[c] is None else str(r[c]) for c in cols) + "\n")
        print(f"\nwrote {len(allrows)} rows to {tsv}")


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    sub.add_parser("arms")
    c = sub.add_parser("check"); c.add_argument("-P", type=int, default=10)
    r = sub.add_parser("run"); r.add_argument("stage", choices=sorted(STAGES))
    r.add_argument("--writer", action="append", choices=sorted(TAG.values()))
    r.add_argument("--arms"); r.add_argument("--case", action="append"); r.add_argument("-P", type=int, default=10)
    s = sub.add_parser("score"); s.add_argument("stage", nargs="*"); s.add_argument("--tsv")
    o = ap.parse_args()
    if o.cmd == "arms":
        arms()
    elif o.cmd == "check":
        check(o.P)
    elif o.cmd == "run":
        ws = [w for w, t in TAG.items() if o.writer and t in o.writer] or None
        run(o.stage, ws, o.arms.split(",") if o.arms else None, o.P, o.case)
    else:
        score(o.stage or list(STAGES), o.tsv)


if __name__ == "__main__":
    sys.exit(main())
