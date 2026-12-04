package gpw

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
)

// readFirstSheet returns the text and number cells of the first worksheet of a
// BIFF8 .xls file, as rows of strings. It reads only the record types that
// plain data exports use; numbers keep their raw value without any cell
// formatting, which is what matters for prices.
//
// A general-purpose library was not used: the one available misreads numbers
// stored as "integer / 100" (Excel's compact form of e.g. 22.15) and turns
// numbers with custom formats into dates.
func readFirstSheet(path string) ([][]string, error) {
	stream, err := workbookStream(path)
	if err != nil {
		return nil, err
	}

	var (
		sst      []string
		sstParts [][]byte
		inSST    bool
		sheets   int
		cells    = map[[2]int]string{}
		maxRow   = -1
		maxCol   = -1
	)
	set := func(row, col int, value string) {
		cells[[2]int{row, col}] = value
		maxRow, maxCol = max(maxRow, row), max(maxCol, col)
	}

	for offset := 0; offset+4 <= len(stream); {
		kind := binary.LittleEndian.Uint16(stream[offset:])
		size := int(binary.LittleEndian.Uint16(stream[offset+2:]))
		offset += 4
		if offset+size > len(stream) {
			return nil, errors.New("truncated record")
		}
		data := stream[offset : offset+size]
		offset += size

		switch kind {
		case recordBOF:
			if len(data) >= 4 && binary.LittleEndian.Uint16(data[2:]) == bofWorksheet {
				sheets++
			}
		case recordEOF:
			if sheets == 1 {
				return toRows(cells, maxRow, maxCol), nil
			}
		case recordSST:
			inSST, sstParts = true, [][]byte{data}
		case recordContinue:
			if inSST {
				sstParts = append(sstParts, data)
			}
		}
		if kind != recordSST && kind != recordContinue && inSST {
			inSST = false
			if sst, err = parseSST(sstParts); err != nil {
				return nil, fmt.Errorf("shared strings: %w", err)
			}
		}
		if sheets != 1 || len(data) < 6 {
			continue
		}

		row, col := int(binary.LittleEndian.Uint16(data)), int(binary.LittleEndian.Uint16(data[2:]))
		switch kind {
		case recordLabelSST:
			if len(data) < 10 {
				return nil, errors.New("short LABELSST record")
			}
			index := int(binary.LittleEndian.Uint32(data[6:]))
			if index >= len(sst) {
				return nil, errors.New("shared string index out of range")
			}
			set(row, col, sst[index])
		case recordLabel:
			text, err := readString(&partsReader{parts: [][]byte{data[6:]}})
			if err != nil {
				return nil, err
			}
			set(row, col, text)
		case recordNumber:
			if len(data) < 14 {
				return nil, errors.New("short NUMBER record")
			}
			set(row, col, formatNumber(math.Float64frombits(binary.LittleEndian.Uint64(data[6:]))))
		case recordRK:
			if len(data) < 10 {
				return nil, errors.New("short RK record")
			}
			set(row, col, formatNumber(decodeRK(binary.LittleEndian.Uint32(data[6:]))))
		case recordMulRK:
			// row, first column, then (xf, rk) pairs of 6 bytes, then the last column.
			for i, p := 0, 4; p+6 <= len(data)-2; i, p = i+1, p+6 {
				set(row, col+i, formatNumber(decodeRK(binary.LittleEndian.Uint32(data[p+2:]))))
			}
		}
	}
	return nil, errors.New("no worksheet found")
}

const (
	recordBOF      = 0x0809
	recordEOF      = 0x000A
	recordSST      = 0x00FC
	recordContinue = 0x003C
	recordLabelSST = 0x00FD
	recordLabel    = 0x0204
	recordNumber   = 0x0203
	recordRK       = 0x027E
	recordMulRK    = 0x00BD
	bofWorksheet   = 0x0010
)

func workbookStream(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	doc, err := mscfb.New(f)
	if err != nil {
		return nil, fmt.Errorf("not an Excel 97-2003 file: %w", err)
	}
	for entry, err := doc.Next(); err == nil; entry, err = doc.Next() {
		if entry.Name == "Workbook" || entry.Name == "Book" {
			return io.ReadAll(entry)
		}
	}
	return nil, errors.New("no workbook stream")
}

// decodeRK unpacks Excel's compact number: either a 30-bit signed integer or
// the top 30 bits of a float64, optionally to be divided by 100.
func decodeRK(rk uint32) float64 {
	var value float64
	if rk&0x02 != 0 {
		value = float64(int32(rk) >> 2)
	} else {
		value = math.Float64frombits(uint64(rk&0xFFFFFFFC) << 32)
	}
	if rk&0x01 != 0 {
		value /= 100
	}
	return value
}

func formatNumber(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func toRows(cells map[[2]int]string, maxRow, maxCol int) [][]string {
	rows := make([][]string, maxRow+1)
	for r := range rows {
		rows[r] = make([]string, maxCol+1)
	}
	for key, value := range cells {
		rows[key[0]][key[1]] = value
	}
	return rows
}

// partsReader reads across an SST record and its CONTINUE records.
type partsReader struct {
	parts [][]byte
	part  int
	pos   int
}

func (r *partsReader) atPartEnd() bool {
	return r.part < len(r.parts) && r.pos == len(r.parts[r.part])
}

func (r *partsReader) next() {
	r.part++
	r.pos = 0
}

func (r *partsReader) read(n int) ([]byte, error) {
	var out []byte
	for n > 0 {
		if r.part >= len(r.parts) {
			return nil, io.ErrUnexpectedEOF
		}
		if r.atPartEnd() {
			r.next()
			continue
		}
		take := min(n, len(r.parts[r.part])-r.pos)
		out = append(out, r.parts[r.part][r.pos:r.pos+take]...)
		r.pos += take
		n -= take
	}
	return out, nil
}

func (r *partsReader) uint(size int) (uint32, error) {
	b, err := r.read(size)
	if err != nil {
		return 0, err
	}
	b = append(b, 0, 0, 0, 0)
	return binary.LittleEndian.Uint32(b), nil
}

// readString reads an XLUnicodeRichExtendedString. When its characters span a
// CONTINUE record, the new record starts with a fresh options byte that says
// whether the rest is one or two bytes per character.
func readString(r *partsReader) (string, error) {
	length, err := r.uint(2)
	if err != nil {
		return "", err
	}
	options, err := r.uint(1)
	if err != nil {
		return "", err
	}
	var runs, extSize uint32
	if options&0x08 != 0 {
		if runs, err = r.uint(2); err != nil {
			return "", err
		}
	}
	if options&0x04 != 0 {
		if extSize, err = r.uint(4); err != nil {
			return "", err
		}
	}

	wide := options&0x01 != 0
	var units []uint16
	for remaining := int(length); remaining > 0; {
		if r.atPartEnd() {
			r.next()
			flag, err := r.uint(1)
			if err != nil {
				return "", err
			}
			wide = flag&0x01 != 0
		}
		if r.part >= len(r.parts) {
			return "", io.ErrUnexpectedEOF
		}
		width := 1
		if wide {
			width = 2
		}
		available := (len(r.parts[r.part]) - r.pos) / width
		take := min(remaining, available)
		if take == 0 {
			return "", io.ErrUnexpectedEOF
		}
		b, _ := r.read(take * width)
		for i := 0; i < take; i++ {
			if wide {
				units = append(units, binary.LittleEndian.Uint16(b[2*i:]))
			} else {
				units = append(units, uint16(b[i]))
			}
		}
		remaining -= take
	}
	if _, err := r.read(int(runs)*4 + int(extSize)); err != nil {
		return "", err
	}
	return string(utf16.Decode(units)), nil
}

func parseSST(parts [][]byte) ([]string, error) {
	r := &partsReader{parts: parts}
	if _, err := r.read(4); err != nil { // total count of strings in the workbook
		return nil, err
	}
	unique, err := r.uint(4)
	if err != nil {
		return nil, err
	}
	strings := make([]string, 0, unique)
	for i := uint32(0); i < unique; i++ {
		s, err := readString(r)
		if err != nil {
			return nil, err
		}
		strings = append(strings, s)
	}
	return strings, nil
}
