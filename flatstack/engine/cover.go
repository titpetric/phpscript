package engine

func (st *execState) cover(slot int) {
	counter := &st.program.coverCounts[slot]
	if st.program.coverAtomic {
		if counter.Load() == 0 {
			counter.CompareAndSwap(0, 1)
		}
		return
	}
	counter.Add(1)
}
