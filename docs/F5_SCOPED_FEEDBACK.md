# Synthetic scoped feedback journal

Use a distinct pre-existing, trusted local directory for each scenario and branch.
This package accepts only SYNTHETIC_OPERATOR_FIXTURE. The mode is a label, never
authentication. Keep it disconnected from agents, owner preferences and canon.
No learning, wording changes or global preferences occur.

Apply recomputes the exact correction preview. The proposal names one scenario,
disrupted history and parameter. Supply confirmation, reason, unique request ID,
candidate digest and ExpectedHead (empty initially). APPROVE selects that
candidate, REJECT retains current selection and RESTORE selects the original.
Each comparison starts from the original baseline. Repeating an identical ID
and request returns the original receipt. Capacity is 256 records.

Replay follows HEAD to immutable JSON objects whose filenames hash the bytes
with head empty. It verifies all ancestors and recomputes receipts. A missing
HEAD is valid only in an empty directory apart from the writer lock. If any objects remain, preserve them and restore from a verified backup. Never infer the latest decision from file times. Local disk custody is assumed. The chain
cannot prove identity or detect removal or rollback of HEAD by an external writer.

On a local Linux filesystem the writer acquires .writer by exclusive mkdir,
syncs the object and directory, then publishes HEAD by synced same-directory
rename. Failed pointer publication may leave an unreferenced object. After
uncertain writes read HEAD and replay before retrying the same request. After a
process crash a residual .writer blocks new writes. Verify no writer remains
and preserve a copy before manually clearing that directory. Tests inject
a pre-publication error. Power-loss behavior and network filesystems are unqualified.
