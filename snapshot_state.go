// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// SnapshotBytes returns the machine state as a .zxs image in memory, for the DZRP CMD_READ_STATE
// command (a free save point from VS Code). It is the same chunk format SaveSnapshot writes to a
// file, assembled from the same per-chunk writers, but without the JSON metadata sidecar (which
// carries only checksums and human-readable fields, not state) and without touching the disk.
// RestoreBytes reads such an image back.
//
// It does not reproduce SaveSnapshot's format logic: the header flags and the chunk writers below
// are the same calls SaveSnapshot makes, so the two cannot drift in what a chunk contains. What is
// duplicated is only the short assembly order, which both must share by definition.
func (zx *ZenZX) SnapshotBytes() ([]byte, error) {
	wasPaused := zx.paused
	zx.paused = true
	defer func() { zx.paused = wasPaused }()

	// A Next is saved whole by its own writer (snapshot_next.go), which already builds an image in
	// memory; reuse it minus the file write.
	if zx.memory.isNext {
		return zx.nextSnapshotImage()
	}

	writer := &bytes.Buffer{}
	header := SnapshotHeader{
		Version:   CurrentSnapshotVersion,
		Timestamp: 0, // READ_STATE is state, not a timestamped save; keep it deterministic
	}
	copy(header.Magic[:], SnapshotMagic)
	switch {
	case zx.isPlus3:
		header.Model = 4
		header.Flags |= FlagPlus3 | Flag128K | FlagHasMetadata
		if zx.io.hasFDC {
			header.Flags |= FlagFDC
			if zx.io.fdc != nil && zx.io.fdc.HasDisk() {
				header.Flags |= FlagDiskPresent
			}
		}
	case zx.is128K:
		header.Model = 1
		header.Flags |= Flag128K | FlagHasMetadata
	default:
		header.Model = 0
		header.Flags |= FlagHasMetadata
	}
	if err := binary.Write(writer, binary.LittleEndian, header); err != nil {
		return nil, fmt.Errorf("writing header: %w", err)
	}

	type chunkW struct {
		name string
		fn   func(*ZenZX, io.Writer) error
		when bool
	}
	steps := []chunkW{
		{"cpu", writeCPUChunk, true},
		{"memory", writeMemoryChunks, true},
		{"screen", writeScreenChunk, true},
		{"io", writeIOChunk, true},
		{"paging", writePagingChunk, zx.is128K || zx.isPlus3},
		{"audio", writeAudioChunk, zx.audio != nil},
		{"fdc", writeFDCChunk, zx.isPlus3 && zx.io.hasFDC && zx.io.fdc != nil},
	}
	for _, s := range steps {
		if !s.when {
			continue
		}
		var b bytes.Buffer
		if err := s.fn(zx, &b); err != nil {
			return nil, fmt.Errorf("writing %s chunk: %w", s.name, err)
		}
		writer.Write(b.Bytes())
	}
	// The disk image chunk follows the FDC chunk when a disk is present.
	if zx.isPlus3 && zx.io.hasFDC && zx.io.fdc != nil && zx.io.fdc.HasDisk() {
		var b bytes.Buffer
		if err := writeDiskChunk(zx, &b); err != nil {
			return nil, fmt.Errorf("writing disk chunk: %w", err)
		}
		writer.Write(b.Bytes())
	}

	if err := binary.Write(writer, binary.LittleEndian, ChunkHeader{ID: ChunkEnd, Size: 0}); err != nil {
		return nil, fmt.Errorf("writing end marker: %w", err)
	}
	return writer.Bytes(), nil
}

// RestoreBytes loads machine state from a .zxs image produced by SnapshotBytes (or any valid .zxs
// bytes), for CMD_WRITE_STATE. It is LoadSnapshotData with no metadata sidecar.
func (zx *ZenZX) RestoreBytes(data []byte) error {
	return zx.LoadSnapshotData(data)
}
