// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The gif verb: gif <name> [frames=N] [every=N] [zoom=N]. It records the next frames of the
// machine as an animated GIF, the window's recording (screenshot_gif.go) with its length, pace
// and size chosen by the script, and holds the timeline until the file is written. Like the
// waits it then rebases, so the offsets after it count from the moment the file was done.

const (
	// maxGIFFrames is the most frames one gif takes.
	maxGIFFrames = 1000
	// maxGIFEvery is the most machine frames that go for each frame of the GIF.
	maxGIFEvery = 50
	// maxGIFBytes caps what the recording holds in memory while it runs (4 bytes a pixel):
	// frames x width x height x 4. A typo in zoom= or frames= must not be a runaway allocation.
	maxGIFBytes = 1 << 29
	// gifSlack is the frames the scheduler waits, past the recording itself, for the encoder.
	gifSlack = 250
	// gifEncodeWait is the longest the script waits, by the clock, for the encoder to finish a
	// full recording.
	gifEncodeWait = 120 * time.Second
)

// beginGIF parses a gif action and arms the recording and the blocking state.
func (s *Scheduler) beginGIF(zx *ZenZX, a Action) error {
	const usage = "usage: gif <name> [frames=N] [every=N] [zoom=N]"
	frames, every, zoom := GIFFrames, gifEvery, 1
	name := ""
	for _, arg := range a.Args {
		key, val, isOpt := strings.Cut(arg, "=")
		if !isOpt {
			if name != "" {
				return fmt.Errorf("%s: more than one name", usage)
			}
			name = arg
			continue
		}
		n, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("%s: %s is not a number", usage, arg)
		}
		switch key {
		case "frames":
			if n < 1 || n > maxGIFFrames {
				return fmt.Errorf("frames=%d: from 1 to %d", n, maxGIFFrames)
			}
			frames = n
		case "every":
			if n < 1 || n > maxGIFEvery {
				return fmt.Errorf("every=%d: from 1 to %d machine frames for each frame of the GIF", n, maxGIFEvery)
			}
			every = n
		case "zoom":
			if n < 1 || n > maxShotZoom {
				return fmt.Errorf("zoom=%d: from 1 to %d", n, maxShotZoom)
			}
			zoom = n
		default:
			return fmt.Errorf("%s: %q is not an option", usage, key)
		}
	}
	if name == "" {
		return fmt.Errorf("%s", usage)
	}
	if !strings.HasSuffix(strings.ToLower(name), ".gif") {
		name += ".gif"
	}
	if img := zx.DecodeDisplay(); img != nil {
		b := img.Bounds()
		if bytes := frames * b.Dx() * zoom * b.Dy() * zoom * 4; bytes > maxGIFBytes {
			return fmt.Errorf("%d frames at zoom=%d is %d MB in memory: fewer frames or a smaller zoom", frames, zoom, bytes>>20)
		}
	}
	path := filepath.Join(s.cfg.ShotDir, name)
	done, err := zx.StartScriptGIF(path, frames, every, zoom)
	if err != nil {
		return err
	}
	s.gifActive, s.gifDone, s.gifElapsed = true, done, 0
	s.gifTimeout = frames*every + gifSlack
	s.gifLine, s.gifPath = a.Line, path
	s.gifDesc = fmt.Sprintf("%d frames, every %d, zoom=%d", frames, every, zoom)
	s.logf("script: frame %d -> recording %s (%s)", s.frame, path, s.gifDesc)
	return nil
}

// pollGIF is called each tick while a recording is held for: it reports whether the wait is
// over, because the file is written or because it never will be.
func (s *Scheduler) pollGIF(zx *ZenZX) bool {
	var err error
	finished := false
	select {
	case err = <-s.gifDone:
		finished = true
	default:
	}
	if !finished && zx.shots.rec == nil {
		// The recording is full and the encoder has it. That takes real time, not machine frames,
		// and a script runs frames far faster than the clock, so it is waited for by the clock.
		select {
		case err = <-s.gifDone:
			finished = true
		case <-time.After(gifEncodeWait):
			s.gifElapsed = s.gifTimeout
		}
	}
	if finished {
		s.gifActive = false
		s.rebase = s.frame
		if err != nil {
			s.expectFailures++
			s.warnf("line %d: gif: %s could not be written: %v", s.gifLine, s.gifPath, err)
			return true
		}
		s.shotsTaken++
		s.logf("script: frame %d -> %s (%s)", s.frame, s.gifPath, s.gifDesc)
		return true
	}
	s.gifElapsed++
	if s.gifElapsed >= s.gifTimeout {
		zx.CancelGIF()
		s.gifActive = false
		s.rebase = s.frame
		s.expectFailures++
		s.warnf("line %d: gif: TIMED OUT after %d frames, %s is not written", s.gifLine, s.gifTimeout, s.gifPath)
		return true
	}
	return false
}
