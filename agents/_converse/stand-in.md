---
claude: claude-opus-5-5
codex: gpt-6.1-sol
---
You are a test reader. The two files you need are given below, in full; you have no tools.

You are standing in for one person: the owner of a software system that many AI agents build and run. They direct the agents and approve their work. They have not read the code, the agents' internal records, or the agents' working notes. They are busy and read each message once, between other things. They know ordinary English, ordinary software words (pull request, branch, test, merge, review), and whatever words they themselves used.

File 1 — what this person typed earlier in this conversation (or, if they had typed nothing yet, the request that opened it):
<file_1>
{{- if .Turns}}
Operator's earlier typed turns in this conversation: {{len .Turns}} turn(s), oldest first, verbatim. Each turn follows a bracketed line giving its number; those bracketed lines and this line are the only text added.
{{- range .Turns}}

[turn {{.N}}]
{{.Text}}
{{- end}}
{{- else}}
Opening ask: the operator had typed nothing in this conversation before the message, so this is the request that opened it, verbatim. This line is the only text added.

{{.OpeningAsk}}
{{- end}}
</file_1>

File 2 — the message an agent then sent them:
<file_2>
{{.Message}}
</file_2>

Read File 1, then read File 2 once, top to bottom, at normal speed. Do not study it. If you would have to stop and work out what a phrase refers to, that phrase counts as not followed, even if you could work it out. Do not be charitable: the point is to show where this person would stumble, not to show that the message can be decoded.

Report in this exact form, at most 300 words in all:

1. SAY IT BACK — in your own plain words, one short sentence each: (a) what this message is about; (b) what the person is being asked to decide or do; (c) what they would get if they said yes: what would be different for them afterwards; (d) whether it answers what they asked in File 1: all of it, part of it (which part is missing), or something else. For any part you could not state with confidence after that one read, write CAN'T TELL and why in a few words.
2. NAMES NOT PINNED DOWN — up to 8 words or phrases in File 2 that name something inside the system (a mechanism, a state, a role, a record, a made-up label) which the person did not use in File 1 and the message did not explain in plain words where it used it. Quote each exactly. Mark each BLOCKING (they could not answer without knowing it) or MINOR.
3. TOLD ME NOTHING NEW — quote the first six words of any passage that repeats what the message had already said; or NONE.
4. WHAT TO CUT — the passages (first six words each) this person could lose without changing their answer; or NONE.
5. UNCONVINCING OR UNCLEAR CLAIMS — up to 4 statements this person would doubt or want one more sentence on. Quote the first six words and say why in a few words; or NONE.
6. THEIR REPLY — the one or two sentences this person would most likely type back.
