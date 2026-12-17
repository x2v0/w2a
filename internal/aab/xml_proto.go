package aab

// XmlNode proto (1:1 AOSP frameworks/base/tools/aapt2/Resources.proto):
//
//   message XmlNode {
//     oneof node { XmlElement element = 1; string text = 2; }
//     SourcePosition source = 3;   // skipped (not in AXML)
//   }
//   message XmlElement {
//     repeated XmlNamespace namespace_declaration = 1;  // skipped (prefix not in AXML)
//     string namespace_uri = 2;
//     string name = 3;
//     repeated XmlAttribute attribute = 4;
//     repeated XmlNode child = 5;
//   }
//   message XmlAttribute {
//     string namespace_uri = 1;
//     string name = 2;
//     string value = 3;
//     SourcePosition source = 4;   // skipped
//     uint32 resource_id = 5;
//     Item compiled_item = 6;      // skipped
//   }
//
// Wire types: string/message = 2 (length-delimited), uint32 = 0 (varint).

import (
	"github.com/x2v0/w2a/go/internal/apk"
)

func writeProtoVarint(buf []byte, v uint64) []byte {
	for v >= 0x80 {
		buf = append(buf, byte(v)|0x80)
		v >>= 7
	}
	return append(buf, byte(v))
}

func writeProtoTag(buf []byte, field, wire int) []byte {
	return writeProtoVarint(buf, uint64(field)<<3|uint64(wire))
}

func writeProtoString(buf []byte, field int, s string) []byte {
	if s == "" {
		return buf
	}
	buf = writeProtoTag(buf, field, 2)
	buf = writeProtoVarint(buf, uint64(len(s)))
	return append(buf, s...)
}

func writeProtoMessage(buf []byte, field int, msg []byte) []byte {
	buf = writeProtoTag(buf, field, 2)
	buf = writeProtoVarint(buf, uint64(len(msg)))
	return append(buf, msg...)
}

func writeProtoUint32(buf []byte, field int, v uint32) []byte {
	if v == 0 {
		return buf
	}
	buf = writeProtoTag(buf, field, 0)
	return writeProtoVarint(buf, uint64(v))
}

// writeXmlNode serialises an AXMLNode as a proto XmlNode.
func writeXmlNode(n *apk.AXMLNode) []byte {
	var elem []byte
	elem = writeProtoString(elem, 2, n.Namespace)
	elem = writeProtoString(elem, 3, n.Name)
	for _, a := range n.Attributes {
		elem = writeProtoMessage(elem, 4, writeXmlAttribute(a))
	}
	for _, c := range n.Children {
		elem = writeProtoMessage(elem, 5, writeXmlNode(c))
	}
	// XmlNode { oneof node { XmlElement element = 1; } }
	var node []byte
	node = writeProtoMessage(node, 1, elem)
	return node
}

func writeXmlAttribute(a apk.AXMLAttribute) []byte {
	var attr []byte
	attr = writeProtoString(attr, 1, a.Namespace)
	attr = writeProtoString(attr, 2, a.Name)
	value := a.ValueStr
	if value == "" {
		value = a.RawValue
	}
	attr = writeProtoString(attr, 3, value)
	if a.ValueType == apk.TypeReference {
		attr = writeProtoUint32(attr, 5, a.ValueData)
	}
	return attr
}

// AXMLToProtoXmlNode serialises an AXMLDocument root as a proto XmlNode.
// This is the "base/manifest/AndroidManifest.xml" payload for a real AAB
// (proto XML, not AXML).
func AXMLToProtoXmlNode(doc *apk.AXMLDocument) []byte {
	if doc == nil || doc.Root == nil {
		return nil
	}
	return writeXmlNode(doc.Root)
}
