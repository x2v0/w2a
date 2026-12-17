package aab

// ARSC -> proto ResourceTable (1:1 AOSP frameworks/base/tools/aapt2/Resources.proto).
//
// MVP: package/type/entry/config_value/item.ref/str/raw_str/file/id/prim.
// Skipped: source_pool, visibility, allow_new, overlayable, staged_id,
// styled_str, attribute, style, array, plural, macro, configuration
// beyond locale/density (proto3 default 0/empty is fine).

import (
	"github.com/x2v0/w2a/go/internal/arsc"
)

func writeStringField(buf []byte, field int, s string) []byte {
	if s == "" {
		return buf
	}
	buf = writeProtoTag(buf, field, 2)
	buf = writeProtoVarint(buf, uint64(len(s)))
	return append(buf, s...)
}

func writeMessageField(buf []byte, field int, msg []byte) []byte {
	buf = writeProtoTag(buf, field, 2)
	buf = writeProtoVarint(buf, uint64(len(msg)))
	return append(buf, msg...)
}

func writeUint32Field(buf []byte, field int, v uint32) []byte {
	if v == 0 {
		return buf
	}
	buf = writeProtoTag(buf, field, 0)
	return writeProtoVarint(buf, uint64(v))
}

func writePackageId(id uint32) []byte { return writeUint32Field(nil, 1, id) }
func writeTypeId(id uint32) []byte    { return writeUint32Field(nil, 1, id) }
func writeEntryId(id uint32) []byte   { return writeUint32Field(nil, 1, id) }

func writeProtoTagUint32(field int, v uint32) []byte {
	var out []byte
	out = writeProtoTag(out, field, 0)
	return writeProtoVarint(out, uint64(v))
}

func writePrimitive(v arsc.ResValue) []byte {
	switch v.DataType {
	case arsc.TypeIntDec:
		return writeProtoTagUint32(6, v.Data)
	case arsc.TypeIntHex:
		return writeProtoTagUint32(7, v.Data)
	case arsc.TypeIntBoolean:
		var out []byte
		out = writeProtoTag(out, 8, 0)
		if v.Data != 0 {
			out = writeProtoVarint(out, 1)
		} else {
			out = writeProtoVarint(out, 0)
		}
		return out
	case arsc.TypeIntColorARGB8:
		return writeProtoTagUint32(9, v.Data)
	case arsc.TypeIntColorRGB8:
		return writeProtoTagUint32(10, v.Data)
	case arsc.TypeIntColorARGB4:
		return writeProtoTagUint32(11, v.Data)
	case arsc.TypeIntColorRGB4:
		return writeProtoTagUint32(12, v.Data)
	}
	return nil
}

func writeItem(tbl *arsc.Table, v arsc.ResValue) []byte {
	var out []byte
	switch v.DataType {
	case arsc.TypeReference:
		var ref []byte
		ref = writeUint32Field(ref, 2, v.Data)
		out = writeMessageField(out, 1, ref)
	case arsc.TypeString:
		var str []byte
		str = writeStringField(str, 1, tbl.ResolveString(v.Data))
		out = writeMessageField(out, 2, str)
	case arsc.TypeIntDec, arsc.TypeIntHex, arsc.TypeIntBoolean,
		arsc.TypeIntColorARGB8, arsc.TypeIntColorRGB8,
		arsc.TypeIntColorARGB4, arsc.TypeIntColorRGB4:
		if prim := writePrimitive(v); prim != nil {
			out = writeMessageField(out, 7, prim)
		}
	}
	return out
}

func writeConfigValue(tbl *arsc.Table, tt *arsc.TableType, ent *arsc.Entry) []byte {
	var out []byte
	var config []byte
	if tt.Config != nil {
		lang := tt.Config.Language()
		if lang != "" {
			cc := tt.Config.Country()
			loc := lang
			if cc != "" {
				loc = lang + "-" + cc
			}
			config = writeStringField(config, 3, loc)
		}
		if d := tt.Config.Density(); d != 0 {
			config = writeUint32Field(config, 18, uint32(d))
		}
	}
	if len(config) > 0 {
		out = writeMessageField(out, 1, config)
	}
	if ent.Value != nil {
		var val []byte
		if item := writeItem(tbl, *ent.Value); len(item) > 0 {
			val = writeMessageField(val, 4, item)
		}
		if len(val) > 0 {
			out = writeMessageField(out, 2, val)
		}
	}
	return out
}

func writeEntry(tbl *arsc.Table, tt *arsc.TableType, idx int) []byte {
	if int(idx) >= len(tt.Offsets) {
		return nil
	}
	off := tt.Offsets[idx]
	if off == 0xFFFFFFFF {
		return nil
	}
	ent, err := arsc.ParseEntry(tt.Raw, int(tt.EntriesStart), off)
	if err != nil || ent == nil {
		return nil
	}
	var out []byte
	out = writeMessageField(out, 1, writeEntryId(uint32(idx)))
	if tt.Raw != nil && int(idx) < len(tt.Offsets) {
		// Name is key string at idx (Table.KeyStrings[idx]).
		// We don't have KeyStrings here; skip (proto3 optional).
	}
	if cv := writeConfigValue(tbl, tt, ent); len(cv) > 0 {
		out = writeMessageField(out, 6, cv)
	}
	return out
}

func writeType(tbl *arsc.Table, tt *arsc.TableType) []byte {
	var out []byte
	out = writeMessageField(out, 1, writeTypeId(uint32(tt.TypeID)))
	if tt.Config == nil || tt.Config.IsDefault() {
		// name is unknown without TypeStrings; skip (proto3 optional).
	}
	for i := 0; i < int(tt.EntryCount); i++ {
		if e := writeEntry(tbl, tt, i); len(e) > 0 {
			out = writeMessageField(out, 3, e)
		}
	}
	return out
}

func writePackage(tbl *arsc.Table, pkg *arsc.Package) []byte {
	var out []byte
	out = writeMessageField(out, 1, writePackageId(pkg.ID))
	out = writeStringField(out, 2, pkg.Name)
	for _, list := range pkg.Types {
		for _, tt := range list {
			out = writeMessageField(out, 3, writeType(tbl, tt))
		}
	}
	return out
}

// ARSCToProtoResourceTable serialises an arsc.Table as proto ResourceTable.
func ARSCToProtoResourceTable(tbl *arsc.Table) []byte {
	if tbl == nil {
		return nil
	}
	var out []byte
	for _, pkg := range tbl.Packages {
		out = writeMessageField(out, 2, writePackage(tbl, pkg))
	}
	return out
}
