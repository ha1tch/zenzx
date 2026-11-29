// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package dzrp_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ha1tch/zenzx/pkg/dzrp"
)

// loaderMachine is a fakeMachine that also takes the loader commands, recording what it got.
type loaderMachine struct {
	fakeMachine
	banks   map[byte][]byte
	slots   map[byte]byte
	iff     bool
	badSlot byte // SetSlot refuses this slot, to exercise the error reply
}

func newLoaderMachine() *loaderMachine {
	return &loaderMachine{
		fakeMachine: fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"},
		banks:       map[byte][]byte{},
		slots:       map[byte]byte{},
		badSlot:     0xFF,
	}
}

func (m *loaderMachine) WriteBank(page byte, data []byte) error {
	m.banks[page] = append([]byte(nil), data...)
	return nil
}

func (m *loaderMachine) SetSlot(slot, bank byte) error {
	if slot == m.badSlot {
		return errors.New("fixed slot")
	}
	m.slots[slot] = bank
	return nil
}

func (m *loaderMachine) SetInterrupts(on bool) { m.iff = on }

// WRITE_BANK: page(1) + 8192 bytes -> `00 00`; the bytes reach the machine under that page.
func TestWriteBankStoresPage(t *testing.T) {
	m := newLoaderMachine()
	c, _ := serve(t, m, nil, true)
	data := bytes.Repeat([]byte{0xA5}, 8192)
	resp, err := c.Do(dzrp.CmdWriteBank, append([]byte{10}, data...))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, []byte{0, 0}) {
		t.Errorf("reply % X, want 00 00 (no error, empty text) as the plugin replies", resp.Payload)
	}
	if got := m.banks[10]; !bytes.Equal(got, data) {
		t.Errorf("page 10 holds %d bytes, want the 8192 sent", len(got))
	}
}

// WRITE_BANK with a size other than 8192 is refused with error 1 and the plugin's text.
func TestWriteBankWrongSizeRefused(t *testing.T) {
	m := newLoaderMachine()
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdWriteBank, append([]byte{10}, make([]byte, 100)...))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) < 2 || resp.Payload[0] != dzrp.ErrGeneral || !bytes.HasSuffix(resp.Payload, []byte{0}) {
		t.Errorf("reply % X, want error 1 and a 0-terminated text", resp.Payload)
	}
	if _, ok := m.banks[10]; ok {
		t.Error("a refused WRITE_BANK reached the machine")
	}
}

// SET_SLOT: slot(1) bank(1) -> error byte; 254 is folded to 255 (both mean ROM) before the
// machine sees it, and a slot the machine refuses comes back as error 1.
func TestSetSlotFoldsROMAndReportsErrors(t *testing.T) {
	m := newLoaderMachine()
	m.badSlot = 3
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdSetSlot, []byte{0, 254})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, []byte{0}) {
		t.Errorf("reply % X, want 00", resp.Payload)
	}
	if m.slots[0] != 255 {
		t.Errorf("slot 0 = %d, want 255 (254 folded)", m.slots[0])
	}
	resp, err = c.Do(dzrp.CmdSetSlot, []byte{3, 11})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, []byte{dzrp.ErrGeneral}) {
		t.Errorf("refused slot replied % X, want 01", resp.Payload)
	}
}

// SET_BORDER writes the colour to port 0xFE; INTERRUPT_ON_OFF sets the interrupt flag. Both
// reply empty.
func TestSetBorderAndInterrupts(t *testing.T) {
	m := newLoaderMachine()
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdSetBorder, []byte{5})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 0 {
		t.Errorf("SET_BORDER reply %d bytes, want empty", len(resp.Payload))
	}
	if m.ports[0x00FE] != 5 {
		t.Errorf("port FE = %d, want 5", m.ports[0x00FE])
	}
	resp, err = c.Do(dzrp.CmdInterruptOnOff, []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) != 0 || !m.iff {
		t.Errorf("INTERRUPT_ON_OFF: reply %d bytes, iff %v; want empty and true", len(resp.Payload), m.iff)
	}
	if _, err = c.Do(dzrp.CmdInterruptOnOff, []byte{0}); err != nil {
		t.Fatal(err)
	}
	if m.iff {
		t.Error("INTERRUPT_ON_OFF 0 left interrupts on")
	}
}

// A machine without the Loader interface answers WRITE_BANK and SET_SLOT with the error byte
// rather than failing the session.
func TestLoaderCommandsWithoutLoader(t *testing.T) {
	m := &fakeMachine{typ: dzrp.MachineZX48K, name: "ZenZX"}
	c, _ := serve(t, m, nil, true)
	resp, err := c.Do(dzrp.CmdWriteBank, append([]byte{10}, make([]byte, 8192)...))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Payload) < 1 || resp.Payload[0] != dzrp.ErrGeneral {
		t.Errorf("WRITE_BANK without a loader replied % X, want error 1", resp.Payload)
	}
	resp, err = c.Do(dzrp.CmdSetSlot, []byte{6, 0})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Payload, []byte{dzrp.ErrGeneral}) {
		t.Errorf("SET_SLOT without a loader replied % X, want 01", resp.Payload)
	}
}
