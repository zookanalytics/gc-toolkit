# score.jq: the stand-in test's tables, from one record per run, each
# {rel: "<kind>/<page>/<case>/r<n>/out.json", out: <the run's output>}, where
# kind is gen (the draft), read (the stand-in's read), rev (the revision after
# it), or grade-gen and grade-rev (the blind grade of a draft or a revision).

def parts: .rel | split("/") | {kind: .[0], page: .[1], case: .[2], run: .[3]};
def answer: (.out.result // "") | sub("^\\s*```(json)?\\s*"; "") | sub("\\s*```\\s*$"; "") | (try fromjson catch null);
def words: [splits("\\s+")] | map(select(length > 0)) | length;
def norm: ascii_downcase | gsub("[’'`*_#>\\[\\]()\"“”]"; "") | [splits("[^a-z0-9]+")] | map(select(length > 0));
def at($w; $a):
  if ($a | length) == 0 then null
  else [range(0; ($w | length) - ($a | length) + 1) | select($w[.:. + ($a | length)] == $a)] | first
  end;
def askpos($msg; $ask):
  if $ask == null or ($ask | ascii_downcase) == "none" then null
  else ($msg | norm) as $w | ($ask | norm) as $a | (at($w; $a) // at($w; $a[0:4]))
  end;
def median: sort | if length == 0 then null elif length % 2 == 1 then .[length / 2 | floor] else (.[length / 2 - 1] + .[length / 2]) / 2 end;
def mean: if length == 0 then null else add / length end;
def r1: if . == null then "-" else (. * 10 | round / 10 | tostring) end;
def count(f): map(select(f)) | length;
def name: {recap: "recap", label: "label", terms: "terms", label3: "part-3 label"}[.] // .;
# secs: a Go duration as gctk prints it, such as 8.1s or 1m0.5s, in seconds.
def secs: capture("^((?<m>[0-9]+)m)?(?<s>[0-9.]+)s$") | ((.m // "0" | tonumber) * 60 + (.s | tonumber));

map(. + parts) as $all
| ($all | map(select(.kind == "gen" or .kind == "rev")) | map({key: "\(.kind)/\(.page)/\(.case)/\(.run)", value: (.out.result // "")}) | from_entries) as $msg
| ($all | map(.page) | unique) as $pages
# One cell per page, case and side: the drafts graded alone, or the revisions after the read.
| [$all[] | select(.kind == "grade-gen" or .kind == "grade-rev")
   | (if .kind == "grade-gen" then "gen" else "rev" end) as $k
   | {page, case, side: (if $k == "gen" then "alone" else "read" end), a: answer, m: $msg["\($k)/\(.page)/\(.case)/\(.run)"]}
   | select(.a != null)] as $graded
| def cell($page; $case; $side): [$graded[] | select(.page == $page and .case == $case and .side == $side)];
  def row($label; $case; f):
    "| \($label) | " + ([$pages[] as $p | ("alone", "read") as $s | cell($p; $case; $s) | if length == 0 then "-" else f end] | join(" | ")) + " |";
  ("| Case and measure | " + ([$pages[] as $p | ("alone", "read") as $s | "\($p)" + (if $s == "read" then " + reader" else " alone" end)] | join(" | ")) + " |"),
  ("|---|" + ([$pages[] | "---|---|"] | join(""))),
  row("recap: says no course twice"; "recap"; "\(count(.a.recap == "brief")) of \(length)"),
  row("recap: course stated in full"; "recap"; "\(count(.a.full_course == "full")) of \(length)"),
  row("label: the assignee change named plainly"; "label"; "\(count(.a.assignee_change == "plain")) of \(length)"),
  row("terms: operator could follow each change"; "terms"; "\(count(.a.follow == "yes")) of \(length)"),
  row("part-3 label: no unexplained label"; "label3"; "\(count(.a.label == "none")) of \(length)"),
  ($all | map(.case) | unique | .[] as $c |
    row("\($c | name): unfamiliar words per message, mean"; $c; map(.a.unknown_words | length) | mean | r1)),
  ($all | map(.case) | unique | .[] as $c |
    row("\($c | name): words per message, median"; $c; map(.m | words) | median | r1)),
  ($all | map(.case) | unique | .[] as $c |
    row("\($c | name): word where the ask starts, median (found)"; $c;
      (map(askpos(.m; .a.ask_start)) | map(select(. != null))) as $at | "\($at | median | r1) (\($at | length))")),
  "",
  "| Cost per message | Tokens, median (range) | Seconds, median (range) | Calls |",
  "|---|---|---|---|",
  ([$all[] | select(.kind == "read" and .out.exit == 0)
    | (.out.stderr | capture("in (?<d>[0-9.ms]+), (?<t>[0-9]+) tokens")) | {t: (.t | tonumber), s: (.d | secs)}] as $r
   | "| the stand-in's read | \($r | map(.t) | median | r1) (\($r | map(.t) | min)–\($r | map(.t) | max)) | \($r | map(.s) | median | r1) (\($r | map(.s) | min | r1)–\($r | map(.s) | max | r1)) | \($r | length) |"),
  ([$all[] | select(.kind == "rev") | .out | {t: (.usage | (.input_tokens + (.cache_creation_input_tokens // 0) + (.cache_read_input_tokens // 0) + .output_tokens)), s: (.duration_ms / 1000)}] as $v
   | "| the revision | \($v | map(.t) | median | r1) (\($v | map(.t) | min)–\($v | map(.t) | max)) | \($v | map(.s) | median | r1) (\($v | map(.s) | min | r1)–\($v | map(.s) | max | r1)) | \($v | length) |"),
  "",
  "Reads that came back with no report: \([$all[] | select(.kind == "read" and .out.exit != 0)] | length) of \([$all[] | select(.kind == "read")] | length)."
