**The stuck prompts.** Beside the store, the read takes the stuck prompts
(`ReadStuck` in `internal/rigboard/stuck.go`). `session.Stuck`
(`services/gctk/session/stuck.go`) owns what a stuck prompt is. Standing's
`Reading.Prompts` (`services/gctk/standing/standing.go`) owns which row's work
each one holds up, and [bead-standing.md](../../docs/bead-standing.md#the-asks)
says what that row reads. `server.stuckPrompts`, and `boardReader.run` for
`board --json`, own what a read of them that fails does. What the list's read
adds to the board's read is
[measured in the search](../../specs/tk-dls5z7f/gas-city-search.md#what-the-read-adds),
the page that records the search behind it.
