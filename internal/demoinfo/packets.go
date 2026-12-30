// Package demoinfo extracts match summaries from Quake and QuakeWorld
// recordings without opening files or executing console commands.
package demoinfo

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"sync"

	qctx "github.com/osm/quake/common/context"
	"github.com/osm/quake/demo/qwz"
	"github.com/osm/quake/packet/svc"
	"github.com/osm/quake/protocol"
	"github.com/osm/quake/protocol/mvd"
	"github.com/osm/quake/qizmo/assets"
	"github.com/osm/quake/qizmo/freq"

	"github.com/osm/qwc/internal/quake"
)

const maxDemoSize = 256 << 20

var qwzTables = sync.OnceValues(func() (*freq.Tables, error) {
	return freq.NewTables(freq.DefaultCompressDat)
})

// Extract accepts a recording, optionally gzip compressed, and its name.
// A readable prefix can yield a useful partial result for a cut-off demo.
func Extract(
	ctx context.Context, src io.Reader, name string,
) (d quake.Recording, err error) {
	// Keep malformed input isolated to one recording even if a packet
	// decoder panics.
	defer func() {
		if recover() != nil {
			err = errors.New("invalid demo packet")
		}
	}()
	if ctx.Err() != nil {
		return d, ctx.Err()
	}
	d.Path = name
	d.Date = recordedDate(name)
	format := quake.DemoFormat(name)
	if format == "" {
		return d, errors.New("unknown recording format")
	}
	if strings.HasSuffix(format, ".GZ") {
		gz, err := gzip.NewReader(src)
		if err != nil {
			return d, err
		}
		defer gz.Close()
		src = gz
		format = strings.TrimSuffix(format, ".GZ")
	}
	src = io.LimitReader(src, maxDemoSize+1)
	if format == "QWZ" {
		raw, err := io.ReadAll(src)
		if err != nil {
			return d, err
		}
		if len(raw) < 4 || len(raw) > maxDemoSize {
			return d, errors.New("invalid QWZ size")
		}
		tables, err := qwzTables()
		if err != nil {
			return d, err
		}
		data, err := qwz.Decode(raw, tables, assets.Embedded())
		if err != nil {
			return d, err
		}
		if len(data) > maxDemoSize {
			return d, errors.New("decoded QWZ too large")
		}
		src = bytes.NewReader(data)
		format = "QWD"
	}

	s := scoreboard{demo: &d}
	err = s.read(ctx, bufio.NewReaderSize(src, 64<<10), format)
	s.finish()
	if ctx.Err() != nil {
		return d, ctx.Err()
	}
	if len(d.Rounds) == 0 {
		return d, errors.New("no recorded match")
	}
	if err != nil || s.badPackets > s.packets/20 {
		d.Status = "Partial"
	}
	return d, nil
}

// Read one record at a time. A truncated tail or an unsupported packet
// should not discard an otherwise useful scoreboard.
func (s *scoreboard) read(
	ctx context.Context, r *bufio.Reader, format string,
) error {
	wire := qctx.New()
	wire.SetIsDem(format == "DEM")
	wire.SetIsMVD(format == "MVD")
	wire.SetIsQWD(format == "QWD")
	opts := svc.Options{QizmoCompatibility: format == "QWD"}

	header := 2 // MVD delta and command
	var cmdSize uint32
	switch format {
	case "DEM":
		header = 16 // message size and three view angles
		if err := skipTrack(r); err != nil {
			return err
		}
	case "QWD":
		header = 5 // timestamp and command
	case "MVD":
		cmdSize = 36
	}
	var buf [16]byte
	var packet []byte
	for ctx.Err() == nil {
		if _, err := io.ReadFull(r, buf[:header]); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var n uint32
		var skip bool
		if format == "DEM" {
			n = binary.LittleEndian.Uint32(buf[:])
		} else {
			cmd := buf[1] & 7
			if format == "QWD" {
				cmd = buf[4]
			}
			if cmd == protocol.DemoCmd && cmdSize == 0 {
				cmdSize = qwdCmdSize(r)
			}
			var err error
			n, skip, err = recordSize(r, cmd, cmdSize)
			if err != nil {
				return err
			}
		}

		if n > 1<<20 {
			return errors.New("oversized demo packet")
		}
		if skip {
			if _, err := r.Discard(int(n)); err != nil {
				return err
			}
			continue
		}
		if cap(packet) < int(n) {
			packet = make([]byte, n)
		}
		packet = packet[:n]
		if _, err := io.ReadFull(r, packet); err != nil {
			return err
		}
		if n == 0 || format == "QWD" && n >= 4 &&
			binary.LittleEndian.Uint32(packet) ==
				protocol.QWConnectionlessSequence {
			continue
		}
		if format == "DEM" {
			packet = s.netQuakeFrame(packet)
		}
		s.packets++
		data, err := svc.ParseGameDataWithOptions(wire, packet, opts)
		if err != nil {
			s.badPackets++
			continue
		}
		s.update(data)
	}
	return ctx.Err()
}

// NetQuake starts with a CD track number. Some early recorders wrote
// a second line break before the first message size.
func skipTrack(r *bufio.Reader) error {
	line, err := r.ReadSlice('\n')
	if err != nil || len(line) > 21 {
		return errors.New("invalid demo header")
	}
	first, err := r.Peek(5)
	if err == nil && first[0] == '\n' &&
		binary.LittleEndian.Uint32(first) > 65536 &&
		binary.LittleEndian.Uint32(first[1:]) < 65536 {
		r.Discard(1)
	}
	return nil
}

// Some QWD writers pad the usual 36-byte command to 40 bytes. Prefer
// the standard size unless only the longer record leads to a valid
// command byte after the next four-byte timestamp.
func qwdCmdSize(r *bufio.Reader) uint32 {
	b, err := r.Peek(45)
	if err == nil && b[36+4] > protocol.DemoSet &&
		b[40+4] <= protocol.DemoSet {
		return 40
	}
	return 36
}

// NetQuake's intermission has no payload. It often follows a CD track
// change and can precede a view change in the same frame. Consume this
// prefix before the wire parser expects a QuakeWorld camera position.
func (s *scoreboard) netQuakeFrame(packet []byte) []byte {
	for len(packet) > 0 {
		switch {
		case packet[0] == protocol.SVCCDTrack && len(packet) >= 3:
			packet = packet[3:]
		case packet[0] == protocol.SVCIntermission:
			s.capture(true)
			packet = packet[1:]
		default:
			return packet
		}
	}
	return packet
}

func recordSize(r io.Reader, cmd byte, cmdSize uint32) (uint32, bool, error) {
	var buf [4]byte
	skip := false
	switch cmd {
	case protocol.DemoCmd:
		return cmdSize, true, nil
	case protocol.DemoSet:
		return 8, true, nil
	case mvd.DemoMultiple:
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return 0, false, err
		}
		skip = buf == [4]byte{} // Hidden MVD messages.
	case mvd.DemoStats:
		skip = true
	case protocol.DemoRead, mvd.DemoSingle, mvd.DemoAll:
	default:
		return 0, false, errors.New("unknown demo command")
	}
	_, err := io.ReadFull(r, buf[:])
	return binary.LittleEndian.Uint32(buf[:]), skip, err
}
