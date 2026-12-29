# F4 offline review desk
Build the exact unreviewed E5 trace via the existing dossier CLI and R008
review_queue.py. build_review_desk.py embeds the JSON in a local HTML file.
No network or account required to use it. Explicit operator label, reason,
revision, edit/accept/reject and preference controls export F3 review JSON.
There is no implicit persistence or user approval. Reopen the original neutral
desk for a fresh session; keep the exported file for replay. A stale/conflicting
revision is rejected server-side by F3. The Go validate-review CLI binds every
candidate to the source history SHA, day, event index and literal canonical
wording; all original events must be covered. Accepted custom wording remains
UNVERIFIED and is never included in the canonical accepted set. This checks
literal witnesses, not semantic entailment, factual claims or operator identity.
Browser test actions are scripted, not Mark's choices.
