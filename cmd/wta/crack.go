package main

import (
	"path/filepath"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/x2v0/w2a/go/internal/apk"
)

// wta patch <apk> --smali <file> -o <out.apk>
// MVP: Распаковывает APK, применяет baksmali/smali (если есть), пересобирает.
func cmdPatch(args []string) {
	fs := flag.NewFlagSet("patch", flag.ExitOnError)
	smaliPath := fs.String("smali", "", "path to modified .smali file")
	outPath := fs.String("o", "", "output APK")
	fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: wta patch <apk> --smali <file> -o <out.apk>")
		os.Exit(2)
	}
	if *smaliPath == "" || *outPath == "" {
		fmt.Fprintln(os.Stderr, "Error: --smali and -o are required")
		os.Exit(2)
	}
	inApk := fs.Arg(0)

	// Проверяем наличие smali/baksmali
	_, errSmali := exec.LookPath("smali")
	_, errBaksmali := exec.LookPath("baksmali")
	if errSmali != nil || errBaksmali != nil {
		fmt.Fprintln(os.Stderr, "Error: 'smali' and 'baksmali' are required in PATH.")
		fmt.Fprintln(os.Stderr, "Install them via: pkg install smali (or download from github)")
		os.Exit(1)
	}

	fmt.Printf("[*] Patching %s with %s -> %s\n", inApk, *smaliPath, *outPath)

	// MVP: baksmali -> cp smali -> smali -> replace classes.dex in APK.
	tmpDir, err := os.MkdirTemp("", "wta-patch-*")
	if err != nil {
		die(err)
	}
	defer os.RemoveAll(tmpDir)

	// 1. baksmali d <apk> -o <tmpdir>
	cmd := exec.Command("baksmali", "d", inApk, "-o", tmpDir)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		die(fmt.Errorf("baksmali: %w", err))
	}

	// 2. cp <smali_path> <tmpdir>/<rel>
	// smali_path must be a path inside tmpDir (e.g. wta/shell/MainActivity.smali)
	rel := *smaliPath
	if filepath.IsAbs(rel) {
		die(fmt.Errorf("patch: --smali must be a relative path inside the decompiled tree (e.g. wta/shell/MainActivity.smali)"))
	}
	dst := filepath.Join(tmpDir, rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		die(err)
	}
	if err := os.Rename(*smaliPath, dst); err != nil {
		// fallback: copy
		data, rerr := os.ReadFile(*smaliPath)
		if rerr != nil {
			die(rerr)
		}
		if werr := os.WriteFile(dst, data, 0o644); werr != nil {
			die(werr)
		}
	}

	// 3. smali a <tmpdir> -o <tmpdir>/classes.dex
	outDex := filepath.Join(tmpDir, "classes.dex")
	cmd = exec.Command("smali", "a", tmpDir, "-o", outDex)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		die(fmt.Errorf("smali: %w", err))
	}

	// 4. Load APK, replace classes.dex, save
	a, err := apk.LoadAPK(inApk)
	if err != nil {
		die(err)
	}
	newDex, err := os.ReadFile(outDex)
	if err != nil {
		die(err)
	}
	a.Archive.ReplaceDeflated("classes.dex", newDex)
	if err := a.SaveAPK(*outPath); err != nil {
		die(err)
	}
	fmt.Println("patch: OK (", *outPath, ") — re-sign with wta sign --v2")
}

// wta frida --class <name> --method <name>
func cmdFrida(args []string) {
	fs := flag.NewFlagSet("frida", flag.ExitOnError)
	cls := fs.String("class", "", "class name")
	method := fs.String("method", "", "method name")
	fs.Parse(args)
	if *cls == "" || *method == "" {
		fmt.Fprintln(os.Stderr, "Usage: wta frida --class <name> --method <name>")
		os.Exit(2)
	}
	fmt.Printf("Java.perform(function() {\n  var clazz = Java.use(\"%s\");\n", *cls)
	fmt.Printf("  clazz.%s.implementation = function() {\n", *method)
	fmt.Printf("    console.log(\"[Frida] %s.%s called\");\n", *cls, *method)
	fmt.Println("    return this." + *method + ".apply(this, arguments);")
	fmt.Println("  };")
	fmt.Println("});")
}

// wta cert --cn "My Cert" -o cert.pem -k key.pem
func cmdCert(args []string) {
	fs := flag.NewFlagSet("cert", flag.ExitOnError)
	cn := fs.String("cn", "Android Debug", "Common Name")
	outCert := fs.String("o", "cert.pem", "output certificate")
	outKey := fs.String("k", "key.pem", "output private key")
	fs.Parse(args)
	
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil { die(err) }

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{CommonName: *cn},
		NotBefore: time.Now(),
		NotAfter: time.Now().Add(365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA: true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil { die(err) }

	certPem := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPem := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	if err := os.WriteFile(*outCert, certPem, 0644); err != nil { die(err) }
	if err := os.WriteFile(*outKey, keyPem, 0600); err != nil { die(err) }

	fmt.Printf("Generated %s and %s\n", *outCert, *outKey)
}

// wta sbom <apk>
func cmdSBOM(args []string) {
	fs := flag.NewFlagSet("sbom", flag.ExitOnError)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: wta sbom <apk>")
		os.Exit(2)
	}
	a, err := apk.LoadAPK(fs.Arg(0))
	if err != nil { die(err) }
	
	known := map[string]string{
		"com/google/firebase": "Firebase",
		"okhttp3": "OkHttp",
		"retrofit2": "Retrofit",
		"io/reactivex": "RxJava",
		"androidx/compose": "Jetpack Compose",
		"com/squareup/picasso": "Picasso",
		"com/bumptech/glide": "Glide",
	}
	found := map[string]bool{}
	
	for _, e := range a.Archive.Entries {
		if strings.HasSuffix(e.Name, ".dex") {
			content := string(e.Data)
			for k, v := range known {
				if strings.Contains(content, k) {
					found[v] = true
				}
			}
		}
	}
	
	if len(found) == 0 {
		fmt.Println("No known libraries found in DEX.")
	} else {
		fmt.Println("Detected libraries:")
		for lib := range found {
			fmt.Println(" -", lib)
		}
	}
}
