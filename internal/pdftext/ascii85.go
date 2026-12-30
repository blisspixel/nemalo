package pdftext

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"reflect"

	"github.com/digitorus/pdf"
)

var errFilter = errors.New("invalid or unsupported PDF stream filter")

// decodeASCII85 implements ISO 32000-1 section 7.4.3. The PDF filter owns
// the mandatory ~> marker. Go's encoding/ascii85 accepts unframed data,
// ignores non-PDF controls and can wrap overflowing five-digit groups.
func decodeASCII85(ctx context.Context, in []byte, limit int64) ([]byte, error) {
	out := make([]byte, 0, min(int64(len(in)), max(0, limit), 32<<10))
	var value uint64
	digits := 0
	for i, c := range in {
		if i%4096 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		switch {
		case isSpace(c):
			continue
		case c == '~':
			if i+1 >= len(in) || in[i+1] != '>' || digits == 1 {
				return nil, errFilter
			}
			for j, b := range in[i+2:] {
				if j%4096 == 0 && ctx.Err() != nil {
					return nil, ctx.Err()
				}
				if !isSpace(b) {
					return nil, errFilter
				}
			}
			if digits == 0 {
				return out, nil
			}
			// Pad the partial group to its upper bound. The final interval
			// can straddle MaxUint32 even for a valid run of 0xff bytes.
			low := value
			for j := digits; j < 5; j++ {
				low *= 85
				value = value*85 + 84
			}
			if low > math.MaxUint32 {
				return nil, errFilter
			}
			if int64(len(out)+digits-1) > limit {
				return nil, ErrBudget
			}
			var buf [4]byte
			binary.BigEndian.PutUint32(buf[:], uint32(min(value, math.MaxUint32)))
			return append(out, buf[:digits-1]...), nil
		case c == 'z' && digits == 0:
			value = 0
		case c >= '!' && c <= 'u':
			value = value*85 + uint64(c-'!')
			digits++
			if digits < 5 {
				continue
			}
			if value > math.MaxUint32 {
				return nil, errFilter
			}
		default:
			return nil, errFilter
		}
		if int64(len(out))+4 > limit {
			return nil, ErrBudget
		}
		out = binary.BigEndian.AppendUint32(out, uint32(value))
		digits, value = 0, 0
	}
	return nil, errFilter
}

// digitorus/pdf v0.3.0 exposes neither a raw reader nor a stream offset
// accessor. Value.Data also decodes filters and loses read errors. Read
// only the parser's scalar offset, never a pointer or dictionary. Fail
// closed if the pinned layout changes. Avoid formatting an untrusted
// recursive object with Value.String or searching the file for markers.
func streamOffset(v pdf.Value) (int64, bool) {
	obj := reflect.ValueOf(v).FieldByName("obj")
	if !obj.IsValid() || obj.Type() != reflect.TypeFor[pdf.Object]() {
		return 0, false
	}
	offset := obj.FieldByName("StreamOffset")
	if offset.Kind() != reflect.Int64 {
		return 0, false
	}
	return offset.Int(), true
}

// ascii85Stream handles only unencrypted ASCII85 and Flate chains. All
// other streams continue through the library's ordinary reader.
func (x *extractor) ascii85Stream(v pdf.Value, limit int64) ([]byte, bool, error) {
	filter := v.Key("Filter")
	count := 1
	if filter.Kind() == pdf.Array {
		count = filter.Len()
	}
	nameAt := func(i int) string {
		if filter.Kind() == pdf.Array {
			return filter.Index(i).Name()
		}
		return filter.Name()
	}
	found := false
	for i := 0; i < count; i++ {
		if i%256 == 0 && x.ctx.Err() != nil {
			return nil, true, x.ctx.Err()
		}
		if nameAt(i) == "ASCII85Decode" {
			found = true
			break
		}
	}
	if !found {
		return nil, false, nil
	}
	if x.src.encrypted {
		return nil, true, errFilter
	}
	if count > 16 {
		return nil, true, ErrBudget
	}
	params := v.Key("DecodeParms")
	if params.Kind() == pdf.Array && params.Len() != count {
		return nil, true, errFilter
	}
	length := v.Key("Length")
	start, ok := streamOffset(v)
	n := length.Int64()
	if !ok || length.Kind() != pdf.Integer || start < 0 || start > int64(len(x.src.data)) || n < 0 || n > int64(len(x.src.data))-start {
		return nil, true, errFilter
	}
	// A short Length must not hide garbage after a plausible marker.
	tail := x.src.data[start+n:]
	tail = bytes.TrimPrefix(tail, []byte("\r"))
	tail = bytes.TrimPrefix(tail, []byte("\n"))
	tail, ok = bytes.CutPrefix(tail, []byte("endstream"))
	if !ok || len(tail) > 0 && !isSpace(tail[0]) && !isDelim(tail[0]) {
		return nil, true, errFilter
	}
	if n > x.src.left || n > x.limits.TotalStreamBytes-x.streamed {
		return nil, true, errDocumentBudget
	}
	x.src.left -= n
	x.streamed += n
	data := x.src.data[start : start+n]
	for i := 0; i < count; i++ {
		if err := x.ctx.Err(); err != nil {
			return nil, true, err
		}
		param := params
		if params.Kind() == pdf.Array {
			param = params.Index(i)
		}
		if param.Err() != nil || !param.IsNull() && param.Kind() != pdf.Dict {
			return nil, true, errFilter
		}
		if pred := param.Key("Predictor"); pred.Err() != nil || !pred.IsNull() && (pred.Kind() != pdf.Integer || pred.Int64() != 1) {
			return nil, true, errFilter
		}
		remaining := x.limits.TotalStreamBytes - x.streamed
		bound := min(x.limits.StreamBytes, remaining)
		if i == count-1 {
			bound = min(bound, limit)
		}
		if bound < 0 {
			return nil, true, ErrBudget
		}
		var err error
		switch nameAt(i) {
		case "ASCII85Decode":
			data, err = decodeASCII85(x.ctx, data, bound)
		case "FlateDecode":
			data, err = inflateStage(data, bound)
		default:
			return nil, true, errFilter
		}
		x.streamed += int64(len(data))
		if errors.Is(err, ErrBudget) && bound == remaining {
			return nil, true, errDocumentBudget
		}
		if err != nil {
			return nil, true, err
		}
	}
	if err := x.ctx.Err(); err != nil {
		return nil, true, err
	}
	return data, true, nil
}

func inflateStage(in []byte, limit int64) ([]byte, error) {
	src := bytes.NewReader(in)
	z, err := zlib.NewReader(src)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(z, limit+1))
	closeErr := z.Close()
	if int64(len(data)) > limit {
		return nil, ErrBudget
	}
	if err != nil || closeErr != nil || src.Len() != 0 {
		return data, errFilter
	}
	return data, nil
}
