// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

// Slots reports the machine's paging as DeZog's memory models count it, for CMD_GET_REGISTERS
// (pkg/dzrp slots.go, liveSlots): what is in each slot now, not the model's reset layout, so
// DeZog's Memory Banks pane follows a program's paging and a breakpoint set by long address in
// a bank the program paged in is matched when it is hit.
//
//   - A 128K, +2, +2A or +3: four 16K slots. RAM bank n is n; a ROM is 8 plus its number (DeZog's
//     ZX128K model has ROM 0 and ROM 1 as 8 and 9; a +3's ROM 2 and 3 report as 10 and 11). The
//     +3's special all-RAM modes put a RAM bank in slot 0 too.
//   - A Next: the eight 8K slots' pages, with the ROM slots as 254 and 255 (the model's).
//   - A 48K, a TS2068: nil, the model's default layout.
func (m *SpectrumMemory) Slots() []uint16 {
	switch {
	case m.isNext:
		out := make([]uint16, 8)
		for s := 0; s < 8; s++ {
			pg := m.nextSlots[s]
			if nextSlotDefersToLegacyROM(uint16(s), pg) {
				out[s] = uint16(254 + s)
				continue
			}
			out[s] = uint16(pg)
		}
		return out
	case m.is128K:
		first := uint16(8 + m.romBank)
		if m.isPlus3 && m.specialPaging {
			first = uint16([4]uint8{0, 4, 4, 4}[m.specialMode&3])
		}
		return []uint16{first, uint16(m.ramBankLow), uint16(m.ramBankHigh), uint16(m.ramBankTop)}
	}
	return nil
}
