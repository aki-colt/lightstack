package media

// During initial discovery a slow tail must not hold back the entire root.
// The final pass reconciles removals and aliases under the same generation.
func (l *Library) publishNew(generation uint64, files map[string]file, batch []Item) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.generation != generation {
		return
	}
	for _, it := range batch {
		x := files[it.ID]
		if id := l.aliases[it.ID]; id != "" {
			it.ID = id
			x.item.ID = id
		}
		if _, exists := l.files[it.ID]; exists {
			continue
		}
		l.byPath = nil
		l.files[it.ID] = x
		l.Items = append(l.Items, it)
	}
}
