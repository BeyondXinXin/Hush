package editor

// FollowBookmarkedLines moves zero-based lines from a previous snapshot of
// this buffer to its current text. A fully deleted line is returned as -1.
func (b *Buffer) FollowBookmarkedLines(before Snapshot, lines []int) Snapshot {
	after := b.Snapshot()
	entries, _, ok := b.entriesSince(before.Version())
	if !ok {
		moveBookmarkedLines(before, after, changesBetween(before.t, after.t), lines)
		return after
	}
	for _, entry := range entries {
		if entry.version > after.Version() {
			break
		}
		next := Snapshot{t: entry.text}
		changes := entry.changes
		if len(changes) == 1 && changes[0].oldStart == 0 && changes[0].oldEnd == before.Len() &&
			changes[0].newStart == 0 && changes[0].newEnd == next.Len() {
			// Reloads and formatters may replace an entire document in one edit.
			changes = changesBetween(before.t, next.t)
		}
		moveBookmarkedLines(before, next, changes, lines)
		before = next
	}
	return after
}

func moveBookmarkedLines(before, after Snapshot, changes []change, lines []int) {
	for i, line := range lines {
		if line < 0 {
			continue
		}
		start := before.LineStart(line)
		end := before.LineEnd(line)
		if line+1 < before.LineCount() {
			end = before.LineStart(line + 1)
		}
		lines[i] = after.LineOf(mapOffset(start, changes, biasRight))
		for _, c := range changes {
			if c.oldStart > start {
				break
			}
			if c.oldEnd < end || c.oldLine == c.oldEndLine || (start >= c.oldEnd && end != start) {
				continue
			}
			if c.newStart == c.newEnd {
				if start < c.oldEnd || start == end && line == before.LineCount()-1 {
					lines[i] = -1
				}
			} else if start < c.oldEnd {
				// A formatter can rewrite several complete lines as a block.
				last := after.LineOf(c.newEnd - 1)
				lines[i] = min(last, c.newLine+line-c.oldLine)
			}
			break
		}
	}
}
