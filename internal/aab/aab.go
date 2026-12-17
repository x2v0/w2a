package aab

// BuildAAB converts an APK into a minimal Android App Bundle (AAB).
//
// MVP / --unsafe: manifest stays as AXML (not proto XmlNode), resources
// stay as resources.arsc (not resources.pb). Structure:
//   BundleConfig.pb
//   base/manifest/AndroidManifest.xml   (AXML)
//   base/dex/classes*.dex
//   base/res/**                         (copied)
//   base/lib/<abi>/*.so                 (copied, if present)
//   base/assets/**                      (copied, if present)
//   base/resources.arsc                 (copied, not resources.pb)
//
// For Play Console you need proto manifest + resources.pb (sessions 2-3).

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
	"github.com/x2v0/w2a/go/internal/arsc"
)

// BuildAAB writes aabPath from apkPath.
func BuildAAB(apkPath, aabPath string) error {
	a, err := apk.LoadAPK(apkPath)
	if err != nil {
		return fmt.Errorf("aab: %w", err)
	}
	if a.Manifest == nil {
		return fmt.Errorf("aab: APK has no manifest")
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}

	// BundleConfig.pb
	if err := add("BundleConfig.pb", BuildBundleConfig()); err != nil {
		return err
	}

	// base/manifest/AndroidManifest.xml — AXML (MVP; not proto).
	mf, err := apk.WriteAXML(a.Manifest)
	if err != nil {
		return fmt.Errorf("aab: write manifest: %w", err)
	}
	if err := add("base/manifest/AndroidManifest.xml", mf); err != nil {
		return err
	}

	// base/dex/, base/res/, base/lib/, base/assets/, base/resources.arsc
	for _, e := range a.Archive.Entries {
		switch {
		case strings.HasPrefix(e.Name, "classes") && strings.HasSuffix(e.Name, ".dex"):
			if err := add("base/dex/"+path.Base(e.Name), e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "res/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "lib/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "assets/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case e.Name == "resources.arsc":
			if err := add("base/resources.arsc", e.Data); err != nil {
				return err
			}
		}
	}

	// BUNDLE-METADATA (empty protobuf placeholder).
	if err := add("BUNDLE-METADATA/com.android.tools.build.libraries/dependencies.pb", []byte{}); err != nil {
		return err
	}

	if err := zw.Close(); err != nil {
		return err
	}
	if err := os.WriteFile(aabPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("aab: write: %w", err)
	}
	return nil
}


// BuildAABProtoManifest is like BuildAAB but writes the manifest as proto
// XmlNode (base/manifest/AndroidManifest.xml) instead of AXML.
// resources.arsc is still kept (session 3 will convert it to resources.pb).
func BuildAABProtoManifest(apkPath, aabPath string) error {
	a, err := apk.LoadAPK(apkPath)
	if err != nil {
		return fmt.Errorf("aab: %w", err)
	}
	if a.Manifest == nil {
		return fmt.Errorf("aab: APK has no manifest")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := add("BundleConfig.pb", BuildBundleConfig()); err != nil {
		return err
	}
	mf := AXMLToProtoXmlNode(a.Manifest)
	if len(mf) == 0 {
		return fmt.Errorf("aab: empty proto manifest")
	}
	if err := add("base/manifest/AndroidManifest.xml", mf); err != nil {
		return err
	}
	for _, e := range a.Archive.Entries {
		switch {
		case strings.HasPrefix(e.Name, "classes") && strings.HasSuffix(e.Name, ".dex"):
			if err := add("base/dex/"+path.Base(e.Name), e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "res/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "lib/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "assets/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case e.Name == "resources.arsc":
			if err := add("base/resources.arsc", e.Data); err != nil {
				return err
			}
		}
	}
	if err := add("BUNDLE-METADATA/com.android.tools.build.libraries/dependencies.pb", []byte{}); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(aabPath, buf.Bytes(), 0o644)
}


// BuildAABProto is like BuildAABProtoManifest but writes base/resources.pb
// (proto ResourceTable) instead of base/resources.arsc.
func BuildAABProto(apkPath, aabPath string) error {
	a, err := apk.LoadAPK(apkPath)
	if err != nil {
		return fmt.Errorf("aab: %w", err)
	}
	if a.Manifest == nil {
		return fmt.Errorf("aab: APK has no manifest")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := add("BundleConfig.pb", BuildBundleConfig()); err != nil {
		return err
	}
	mf := AXMLToProtoXmlNode(a.Manifest)
	if len(mf) == 0 {
		return fmt.Errorf("aab: empty proto manifest")
	}
	if err := add("base/manifest/AndroidManifest.xml", mf); err != nil {
		return err
	}
	if e := a.Archive.Get("resources.arsc"); e != nil {
		t, err := arsc.ParseTable(e.Data)
		if err != nil {
			return fmt.Errorf("aab: parse resources.arsc: %w", err)
		}
		if err := add("base/resources.pb", ARSCToProtoResourceTable(t)); err != nil {
			return err
		}
	}
	for _, e := range a.Archive.Entries {
		switch {
		case strings.HasPrefix(e.Name, "classes") && strings.HasSuffix(e.Name, ".dex"):
			if err := add("base/dex/"+path.Base(e.Name), e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "res/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "lib/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		case strings.HasPrefix(e.Name, "assets/"):
			if err := add("base/"+e.Name, e.Data); err != nil {
				return err
			}
		}
	}
	if err := add("BUNDLE-METADATA/com.android.tools.build.libraries/dependencies.pb", []byte{}); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(aabPath, buf.Bytes(), 0o644)
}
