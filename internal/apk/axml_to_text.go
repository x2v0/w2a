// Package apk — AXML → readable text XML for `wta dump-manifest`.
package apk

import (
	"bytes"
	"fmt"
	"strings"
)

const androidNs = "http://schemas.android.com/apk/res/android"
const autoNs = "http://schemas.android.com/apk/res-auto"
const toolsNs = "http://schemas.android.com/apk/res/tools"

// WriteTextXML renders an AXMLDocument as human-readable XML.
// Returns nil if doc is empty.
func WriteTextXML(doc *AXMLDocument) []byte {
	if doc == nil || doc.Root == nil {
		return nil
	}
	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n")
	writeTextNode(&buf, doc.Root, 0)
	return buf.Bytes()
}

func writeTextNode(buf *bytes.Buffer, n *AXMLNode, indent int) {
	if n == nil {
		return
	}
	prefix := strings.Repeat("  ", indent)
	tag := tagName(n)
	buf.WriteString(prefix)
	buf.WriteString("<")
	buf.WriteString(tag)

	// root: declare android xmlns if any attribute uses it
	if indent == 0 && hasNsDeep(n, androidNs) {
		buf.WriteString(` xmlns:android="` + androidNs + `"`)
	}

	for _, a := range n.Attributes {
		buf.WriteString(" ")
		buf.WriteString(attrName(a))
		buf.WriteString(`="`)
		buf.WriteString(xmlEscape(attrValue(a)))
		buf.WriteString(`"`)
	}

	if len(n.Children) == 0 && n.Text == "" {
		buf.WriteString("/>\n")
		return
	}
	buf.WriteString(">\n")
	if n.Text != "" {
		buf.WriteString(prefix)
		buf.WriteString("  ")
		buf.WriteString(xmlEscape(n.Text))
		buf.WriteString("\n")
	}
	for _, c := range n.Children {
		writeTextNode(buf, c, indent+1)
	}
	buf.WriteString(prefix)
	buf.WriteString("</")
	buf.WriteString(tag)
	buf.WriteString(">\n")
}

func hasNs(n *AXMLNode, ns string) bool {
	for _, a := range n.Attributes {
		if a.Namespace == ns {
			return true
		}
	}
	return false
}

// hasNsDeep reports whether any node in the subtree uses the namespace.
func hasNsDeep(n *AXMLNode, ns string) bool {
	if n == nil {
		return false
	}
	if hasNs(n, ns) {
		return true
	}
	for _, c := range n.Children {
		if hasNsDeep(c, ns) {
			return true
		}
	}
	return false
}

func tagName(n *AXMLNode) string {
	if n.Namespace != "" {
		return nsPrefix(n.Namespace) + ":" + n.Name
	}
	return n.Name
}

func attrName(a AXMLAttribute) string {
	if a.Namespace != "" {
		return nsPrefix(a.Namespace) + ":" + a.Name
	}
	return a.Name
}

func nsPrefix(ns string) string {
	switch ns {
	case androidNs:
		return "android"
	case autoNs:
		return "app"
	case toolsNs:
		return "tools"
	}
	return "ns"
}

func attrValue(a AXMLAttribute) string {
	if a.ValueStr != "" {
		return a.ValueStr
	}
	switch a.ValueType {
	case TypeReference:
		return fmt.Sprintf("@0x%08x", a.ValueData)
	case TypeIntDec:
		return fmt.Sprintf("%d", int32(a.ValueData))
	case TypeIntHex:
		return fmt.Sprintf("0x%x", a.ValueData)
	case TypeIntBoolean:
		if a.ValueData != 0 {
			return "true"
		}
		return "false"
	case TypeIntColorARGB8, TypeIntColorRGB8, TypeIntColorARGB4, TypeIntColorRGB4:
		return fmt.Sprintf("#%08x", a.ValueData)
	}
	if a.RawValue != "" {
		return a.RawValue
	}
	return fmt.Sprintf("0x%x", a.ValueData)
}

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&apos;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
