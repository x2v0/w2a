package apk

import (
	"os"
	"strings"
	"testing"
)

func mkDoc(root *AXMLNode) *AXMLDocument {
	return &AXMLDocument{Root: root}
}

func TestWriteTextXMLNil(t *testing.T) {
	if got := WriteTextXML(nil); got != nil {
		t.Fatalf("nil doc -> %q, want nil", got)
	}
	if got := WriteTextXML(&AXMLDocument{}); got != nil {
		t.Fatalf("empty doc -> %q, want nil", got)
	}
}

func TestWriteTextXMLBasic(t *testing.T) {
	root := &AXMLNode{
		Name: "manifest",
		Attributes: []AXMLAttribute{
			{Name: "package", ValueType: TypeString, ValueStr: "com.example.app"},
		},
	}
	doc := mkDoc(root)
	out := string(WriteTextXML(doc))

	if !strings.HasPrefix(out, "<?xml version=\"1.0\" encoding=\"utf-8\"?>") {
		t.Fatalf("missing xml decl: %q", out)
	}
	if !strings.Contains(out, `<manifest package="com.example.app"/>`) {
		t.Fatalf("missing manifest self-closing: %q", out)
	}
}

func TestWriteTextXMLEscape(t *testing.T) {
	root := &AXMLNode{
		Name: "root",
		Attributes: []AXMLAttribute{
			{Name: "q", ValueType: TypeString, ValueStr: `a&b<c>d"e'f`},
		},
	}
	out := string(WriteTextXML(mkDoc(root)))
	want := `q="a&amp;b&lt;c&gt;d&quot;e&apos;f"`
	if !strings.Contains(out, want) {
		t.Fatalf("escape failed: got %q, want %q", out, want)
	}
}

func TestWriteTextXMLTypes(t *testing.T) {
	cases := []struct {
		name  string
		attr  AXMLAttribute
		want  string
	}{
		{"str", AXMLAttribute{Name: "s", ValueType: TypeString, ValueStr: "hello"}, `s="hello"`},
		{"dec", AXMLAttribute{Name: "i", ValueType: TypeIntDec, ValueData: 42}, `i="42"`},
		{"bool-true", AXMLAttribute{Name: "b", ValueType: TypeIntBoolean, ValueData: 1}, `b="true"`},
		{"bool-false", AXMLAttribute{Name: "b", ValueType: TypeIntBoolean, ValueData: 0}, `b="false"`},
		{"ref", AXMLAttribute{Name: "r", ValueType: TypeReference, ValueData: 0x7f0e0000}, `r="@0x7f0e0000"`},
		{"hex", AXMLAttribute{Name: "h", ValueType: TypeIntHex, ValueData: 0xff}, `h="0xff"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &AXMLNode{Name: "root", Attributes: []AXMLAttribute{tc.attr}}
			out := string(WriteTextXML(mkDoc(root)))
			if !strings.Contains(out, tc.want) {
				t.Fatalf("got %q, want substring %q", out, tc.want)
			}
		})
	}
}

func TestWriteTextXMLNested(t *testing.T) {
	leaf := &AXMLNode{Name: "leaf"}
	mid := &AXMLNode{Name: "mid", Children: []*AXMLNode{leaf}}
	root := &AXMLNode{Name: "root", Children: []*AXMLNode{mid}}
	out := string(WriteTextXML(mkDoc(root)))

	if !strings.Contains(out, "  <mid>") {
		t.Fatalf("mid indent missing: %q", out)
	}
	if !strings.Contains(out, "    <leaf/>") {
		t.Fatalf("leaf indent missing: %q", out)
	}
}

// Bug guard: xmlns:android must be declared on root if ANY node uses it,
// not only the root itself. Before hasNsDeep, this produced invalid XML.
func TestWriteTextXMLNsFromChild(t *testing.T) {
	app := &AXMLNode{
		Name: "application",
		Attributes: []AXMLAttribute{
			{Name: "label", Namespace: androidNs, ValueType: TypeString, ValueStr: "x"},
		},
	}
	root := &AXMLNode{Name: "manifest", Children: []*AXMLNode{app}}
	out := string(WriteTextXML(mkDoc(root)))

	if !strings.Contains(out, `xmlns:android="`+androidNs+`"`) {
		t.Fatalf("xmlns:android missing on root (bug #hasNs): %q", out)
	}
	if !strings.Contains(out, `android:label="x"`) {
		t.Fatalf("android:label missing: %q", out)
	}
}

func TestWriteTextXMLRealAPK(t *testing.T) {
	apkPath := os.Getenv("WTA_TEST_APK")
	if apkPath == "" {
		apkPath = findShellTemplate()
	}
	if apkPath == "" {
		t.Skip("no WTA_TEST_APK and shell_webview.apk not found")
	}
	a, err := LoadAPK(apkPath)
	if err != nil {
		t.Fatal(err)
	}
	out := WriteTextXML(a.Manifest)
	if len(out) < 100 {
		t.Fatalf("output too small: %d bytes", len(out))
	}
	s := string(out)
	if !strings.Contains(s, "<manifest") {
		t.Fatalf("missing <manifest>: %q", s[:200])
	}
	if !strings.Contains(s, "</manifest>") {
		t.Fatalf("missing </manifest>")
	}
}
