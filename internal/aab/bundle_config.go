package aab

// BundleConfig.pb — minimal protobuf (Android App Bundle, bundletool).
// Field 1: version (string). Field 2: compression (message, empty for MVP).
//
// Wire format: tag = (field_number << 3) | wire_type.
//   varint = 0, length-delimited = 2.

import (
	"encoding/binary"
)

const BundleConfigVersion = "1.0.0"

// writeVarint appends a varint to buf.
func writeVarint(buf []byte, v uint64) []byte {
	for v >= 0x80 {
		buf = append(buf, byte(v)|0x80)
		v >>= 7
	}
	return append(buf, byte(v))
}

// writeTag appends a field tag (wire type 2, length-delimited).
func writeTag(buf []byte, field int) []byte {
	return writeVarint(buf, uint64(field)<<3|2)
}

// writeString appends a length-delimited field.
func writeString(buf []byte, field int, s string) []byte {
	buf = writeTag(buf, field)
	buf = writeVarint(buf, uint64(len(s)))
	return append(buf, s...)
}

// writeMessage appends an empty length-delimited message field.
func writeEmptyMessage(buf []byte, field int) []byte {
	buf = writeTag(buf, field)
	return append(buf, 0)
}

// BuildBundleConfig returns the serialised BundleConfig.pb:
//   version: "1.0.0"            (field 1, string)
//   compression: { }            (field 2, empty message)
func BuildBundleConfig() []byte {
	var buf []byte
	buf = writeString(buf, 1, BundleConfigVersion)
	buf = writeEmptyMessage(buf, 2)
	return buf
}

// ParseBundleConfigVersion decodes the version (field 1) from BundleConfig.pb.
// Used by tests and by future bundletool compatibility checks.
func ParseBundleConfigVersion(data []byte) (string, error) {
	pos := 0
	for pos < len(data) {
		tag, n := binary.Uvarint(data[pos:])
		if n <= 0 {
			break
		}
		pos += n
		field := int(tag >> 3)
		wire := tag & 7
		switch wire {
		case 0: // varint
			_, n := binary.Uvarint(data[pos:])
			if n <= 0 {
				return "", nil
			}
			pos += n
		case 2: // length-delimited
			ln, n := binary.Uvarint(data[pos:])
			if n <= 0 {
				return "", nil
			}
			pos += n
			if pos+int(ln) > len(data) {
				return "", nil
			}
			val := data[pos : pos+int(ln)]
			pos += int(ln)
			if field == 1 {
				return string(val), nil
			}
		default:
			return "", nil
		}
	}
	return "", nil
}
