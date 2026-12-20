PR #2207: the rebuilt version needs your review

PR #2207 was rebuilt on main's shared status reader, and GitHub still counts your 11-06 approval of the earlier version, so it is held until you look at the new diff. Arch and correctness approve the rebuild. Demo found one visual defect: a held row the operator does not owe still gets the gold "needs you" marker, which has its own fix.

I recommend reviewing the rebuilt diff and approving it, then clearing the merge gate so it can land. If the marker must be fixed first, keep the gate and send the PR back.
