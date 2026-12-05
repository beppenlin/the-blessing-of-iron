// Ferrum Reclamation's FERRUMD1 decoder reconstructs a sealed UnityFS archive
// from exact stock bytes and a gzip-compressed recipe.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type ferrumBlock struct {
	rawSize, packedSize uint32
	method              uint16
	recipe              []byte
}

type ferrumSource struct {
	wire     *bufio.Reader
	base     *os.File
	baseSize int64
	left     uint64
	op       byte
	offset   int64
	opLeft   uint32
}

func ferrumRead(r io.Reader, v interface{}) error {
	return binary.Read(r, binary.LittleEndian, v)
}

func (s *ferrumSource) next() error {
	var err error
	s.op, err = s.wire.ReadByte()
	if err != nil {
		return err
	}
	switch s.op {
	case 1:
		var at uint64
		if err = ferrumRead(s.wire, &at); err != nil {
			return err
		}
		if at > uint64(s.baseSize) {
			return fmt.Errorf("COPY offset outside stock bundle")
		}
		s.offset = int64(at)
	case 2:
		// Literal payload follows its length.
	default:
		return fmt.Errorf("unexpected raw-data opcode %d", s.op)
	}
	if err = ferrumRead(s.wire, &s.opLeft); err != nil {
		return err
	}
	if s.opLeft == 0 || uint64(s.opLeft) > s.left {
		return fmt.Errorf("raw-data operation has invalid length %d", s.opLeft)
	}
	if s.op == 1 && int64(s.opLeft) > s.baseSize-s.offset {
		return fmt.Errorf("COPY range exceeds stock bundle")
	}
	return nil
}

func (s *ferrumSource) fill(raw []byte) error {
	for len(raw) > 0 {
		if s.opLeft == 0 {
			if err := s.next(); err != nil {
				return err
			}
		}
		n := len(raw)
		if uint64(n) > uint64(s.opLeft) {
			n = int(s.opLeft)
		}
		var err error
		if s.op == 1 {
			var read int
			read, err = s.base.ReadAt(raw[:n], s.offset)
			if read != n && err == nil {
				err = io.ErrUnexpectedEOF
			}
			s.offset += int64(n)
		} else {
			_, err = io.ReadFull(s.wire, raw[:n])
		}
		if err != nil {
			return err
		}
		s.opLeft -= uint32(n)
		s.left -= uint64(n)
		raw = raw[n:]
	}
	return nil
}

func ferrumLength(recipe []byte, pos *int, nibble, max int) (int, error) {
	n := nibble
	if nibble == 15 {
		for {
			if *pos >= len(recipe) {
				return 0, io.ErrUnexpectedEOF
			}
			increment := int(recipe[*pos])
			*pos += 1
			n += increment
			if n > max {
				return 0, fmt.Errorf("LZ4 length exceeds raw block")
			}
			if increment != 255 {
				break
			}
		}
	}
	if n > max {
		return 0, fmt.Errorf("LZ4 length exceeds raw block")
	}
	return n, nil
}

func ferrumEncodeBlock(w *bufio.Writer, b ferrumBlock, raw []byte) error {
	if b.method == 9 {
		packed, err := compressHC9(raw, int(b.packedSize))
		if err != nil {
			return err
		}
		if len(packed) != int(b.packedSize) {
			return fmt.Errorf("HC9 encoded size %d differs from expected %d", len(packed), b.packedSize)
		}
		_, err = w.Write(packed)
		return err
	}
	if b.method == 0 {
		_, err := w.Write(raw)
		return err
	}
	pos, used, packed := 0, 0, 0
	for pos < len(b.recipe) {
		start := pos
		token := b.recipe[pos]
		pos++
		n, err := ferrumLength(b.recipe, &pos, int(token>>4), len(raw)-used)
		if err != nil {
			return err
		}
		if _, err = w.Write(b.recipe[start:pos]); err != nil {
			return err
		}
		if _, err = w.Write(raw[used : used+n]); err != nil {
			return err
		}
		used += n
		packed += pos - start + n
		if pos == len(b.recipe) {
			break
		}

		start = pos
		if pos+2 > len(b.recipe) {
			return io.ErrUnexpectedEOF
		}
		offset := int(binary.LittleEndian.Uint16(b.recipe[pos : pos+2]))
		pos += 2
		if offset == 0 || offset > used {
			return fmt.Errorf("invalid LZ4 offset %d", offset)
		}
		length, err := ferrumLength(b.recipe, &pos, int(token&15), len(raw)-used-4)
		if err != nil {
			return err
		}
		length += 4
		if !bytes.Equal(raw[used:used+length], raw[used-offset:used-offset+length]) {
			return fmt.Errorf("LZ4 match bytes differ from supplied raw stream")
		}
		if _, err = w.Write(b.recipe[start:pos]); err != nil {
			return err
		}
		packed += pos - start
		used += length
	}
	if used != len(raw) || packed != int(b.packedSize) {
		return fmt.Errorf("LZ4 readback size mismatch (raw %d/%d, compressed %d/%d)", used, len(raw), packed, b.packedSize)
	}
	return nil
}

func ferrumDescriptors(r *bufio.Reader) ([]byte, []byte, []ferrumBlock, uint64, error) {
	var sig [8]byte
	if _, err := io.ReadFull(r, sig[:]); err != nil {
		return nil, nil, nil, 0, err
	}
	if string(sig[:]) != "FERRUMD1" {
		return nil, nil, nil, 0, fmt.Errorf("unsupported patch signature")
	}
	var n uint32
	if err := ferrumRead(r, &n); err != nil {
		return nil, nil, nil, 0, err
	}
	if n == 0 || n > 32<<20 {
		return nil, nil, nil, 0, fmt.Errorf("invalid UnityFS header length %d", n)
	}
	header := make([]byte, n)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, nil, nil, 0, err
	}
	if err := ferrumRead(r, &n); err != nil {
		return nil, nil, nil, 0, err
	}
	if n > 32<<20 {
		return nil, nil, nil, 0, fmt.Errorf("invalid UnityFS trailer length %d", n)
	}
	tail := make([]byte, n)
	if _, err := io.ReadFull(r, tail); err != nil {
		return nil, nil, nil, 0, err
	}
	if err := ferrumRead(r, &n); err != nil {
		return nil, nil, nil, 0, err
	}
	if n == 0 || n > 1<<20 {
		return nil, nil, nil, 0, fmt.Errorf("invalid block count %d", n)
	}
	blocks := make([]ferrumBlock, n)
	var rawTotal, recipeTotal uint64
	for i := range blocks {
		b := &blocks[i]
		var size uint32
		for _, field := range []interface{}{&b.rawSize, &b.packedSize, &b.method, &size} {
			if err := ferrumRead(r, field); err != nil {
				return nil, nil, nil, 0, err
			}
		}
		rawTotal += uint64(b.rawSize)
		recipeTotal += uint64(size)
		if b.rawSize > 64<<20 || b.packedSize > 72<<20 || size > b.packedSize || recipeTotal > 256<<20 || rawTotal > 16<<30 {
			return nil, nil, nil, 0, fmt.Errorf("block %d exceeds size bounds", i)
		}
		switch b.method {
		case 0:
			if size != 0 || b.packedSize != b.rawSize {
				return nil, nil, nil, 0, fmt.Errorf("invalid stored block %d", i)
			}
		case 9:
			if size != 0 || b.packedSize == 0 {
				return nil, nil, nil, 0, fmt.Errorf("invalid deterministic HC9 block %d", i)
			}
		case 2, 3:
			if size == 0 {
				return nil, nil, nil, 0, fmt.Errorf("empty LZ4 recipe in block %d", i)
			}
		default:
			return nil, nil, nil, 0, fmt.Errorf("unsupported compression %d in block %d", b.method, i)
		}
		b.recipe = make([]byte, size)
		if _, err := io.ReadFull(r, b.recipe); err != nil {
			return nil, nil, nil, 0, err
		}
	}
	return header, tail, blocks, rawTotal, nil
}

// applyDelta exclusively creates outputPath. The caller supplies a temporary
// path and verifies the full output checksum before installation.
func applyDelta(originalPath, patchPath, outputPath string) (err error) {
	base, err := os.Open(originalPath)
	if err != nil {
		return err
	}
	defer base.Close()
	info, err := base.Stat()
	if err != nil {
		return err
	}
	f, err := os.Open(patchPath)
	if err != nil {
		return err
	}
	defer f.Close()
	input := bufio.NewReader(f)
	gz, err := gzip.NewReader(input)
	if err != nil {
		return err
	}
	defer gz.Close()
	gz.Multistream(false)
	wire := bufio.NewReaderSize(gz, 64<<10)
	header, tail, blocks, total, err := ferrumDescriptors(wire)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(outputPath)
		}
	}()
	w := bufio.NewWriterSize(out, 128<<10)
	if _, err = w.Write(header); err != nil {
		return err
	}
	src := ferrumSource{wire: wire, base: base, baseSize: info.Size(), left: total}
	var raw []byte
	for i, block := range blocks {
		if cap(raw) < int(block.rawSize) {
			raw = make([]byte, block.rawSize)
		}
		raw = raw[:block.rawSize]
		if err = src.fill(raw); err != nil {
			return fmt.Errorf("raw block %d: %w", i, err)
		}
		if err = ferrumEncodeBlock(w, block, raw); err != nil {
			return fmt.Errorf("compressed block %d: %w", i, err)
		}
	}
	end, err := wire.ReadByte()
	if err != nil {
		return err
	}
	if src.left != 0 || src.opLeft != 0 || end != 0 {
		return fmt.Errorf("invalid patch end")
	}
	// An additional read validates gzip's CRC and final length.
	if _, err = wire.ReadByte(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("extra raw bytes after patch end")
		}
		return err
	}
	if _, err = input.ReadByte(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("extra gzip data after patch")
		}
		return err
	}
	if _, err = w.Write(tail); err != nil {
		return err
	}
	if err = w.Flush(); err != nil {
		return err
	}
	return out.Sync()
}
