package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/x2v0/w2a/go/internal/apksig"
	"github.com/x2v0/w2a/go/internal/signing"
	v4sign "github.com/x2v0/w2a/go/internal/v4"
)

func cmdSign(args []string) {
	fs := flag.NewFlagSet("sign", flag.ExitOnError)
	out := fs.String("o", "", "output APK (default: <apk>-signed.apk)")
	ks := fs.String("ks", "", "keystore path (PEM: cert + RSA key)")
	v1 := fs.Bool("v1", false, "v1 scheme")
	v2 := fs.Bool("v2", false, "v2 scheme")
	v3 := fs.Bool("v3", false, "v3 scheme")
	v31 := fs.Bool("v3.1", false, "v3.1 scheme (rotation + lineage)")
	v4 := fs.Bool("v4", false, "v4 scheme (writes .idsig)")
	lineagePath := fs.String("lineage", "", "old PEM cert/key for v3.1 rotation")
	wtaYAML := fs.String("c", "", "wta.yaml path (default: next to APK)")
	generate := fs.Bool("generate", false, "generate PEM keystore instead of signing")
	cn := fs.String("cn", "", "DN: Common Name (for --generate)")
	org := fs.String("org", "", "DN: Organization (for --generate)")
	ou := fs.String("ou", "", "DN: Organizational Unit (for --generate)")
	loc := fs.String("loc", "", "DN: Locality (for --generate)")
	state := fs.String("state", "", "DN: State (for --generate)")
	country := fs.String("country", "", "DN: Country (for --generate)")
	validity := fs.Int("validity", 10000, "cert validity days (for --generate)")
	keysize := fs.Int("keysize", 2048, "RSA keysize (for --generate)")
	force := fs.Bool("force", false, "overwrite existing keystore (for --generate)")
	noConfig := fs.Bool("no-config", false, "don't update sign.yaml (for --generate)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta sign [flags] <apk>")
		fmt.Fprintln(os.Stderr, "\nPure Go: v1/v2/v3/v3.1/v4 (no apksigner, no keytool).")
		fmt.Fprintln(os.Stderr, "Keystore: PEM (CERTIFICATE + RSA PRIVATE KEY).")
		fs.PrintDefaults()
	}

	{
		valueFlags := map[string]bool{
			"o": true, "ks": true, "c": true, "lineage": true,
			"cn": true, "org": true, "ou": true, "loc": true,
			"state": true, "country": true,
			"validity": true, "keysize": true,
		}
		norm := func(a string) string { return strings.TrimLeft(a, "-") }
		var flagArgs, posArgs []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			if strings.HasPrefix(a, "-") {
				flagArgs = append(flagArgs, a)
				if strings.Contains(a, "=") {
					continue
				}
				if valueFlags[norm(a)] && i+1 < len(args) {
					i++
					flagArgs = append(flagArgs, args[i])
				}
			} else {
				posArgs = append(posArgs, a)
			}
		}
		args = append(flagArgs, posArgs...)
	}
	fs.Parse(args)

	if *generate {
		if fs.NArg() > 0 {
			fmt.Fprintln(os.Stderr, "wta sign --generate: no <apk> expected")
			os.Exit(1)
		}
		ksPath := signing.ExpandHome(*ks)
		if ksPath == "" {
			ksPath = signing.ExpandHome("~/.config/w2a/keystore.pem")
		}
		err := generateKeystore(generateOpts{
			Out: ksPath, KeyAlias: "wta",
			CN: *cn, O: *org, OU: *ou,
			L: *loc, ST: *state, C: *country,
			Validity: *validity, KeySize: *keysize,
			Force: *force, NoConfig: *noConfig,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "wta sign --generate: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	apkPath := fs.Arg(0)
	if _, err := os.Stat(apkPath); err != nil {
		fmt.Fprintf(os.Stderr, "wta sign: %v\n", err)
		os.Exit(1)
	}

	// Resolve keystore: CLI > env > project > global.
	global := signing.LoadGlobal()
	projectYAML := *wtaYAML
	if projectYAML == "" {
		projectYAML = filepath.Join(filepath.Dir(apkPath), "wta.yaml")
	}
	project := signing.LoadProject(projectYAML)
	ksPath := *ks
	if ksPath == "" {
		ksPath = os.Getenv("WTA_KEYSTORE")
	}
	if ksPath == "" {
		ksPath = project.Keystore
	}
	if ksPath == "" {
		ksPath = global.Keystore
	}
	if ksPath == "" {
		ksPath = signing.ExpandHome("~/.config/w2a/keystore.pem")
	}
	ksPath = signing.ExpandHome(ksPath)

	cert, key, err := loadPEM(ksPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wta sign: %v\n", err)
		os.Exit(1)
	}

	explicit := *v1 || *v2 || *v3 || *v31 || *v4
	opts := apksig.Options{
		Cert: cert, Key: key,
		V1: *v1 || !explicit, V2: *v2 || !explicit,
		V3: *v3, V31: *v31,
	}
	if *v31 {
		if *lineagePath == "" {
			fmt.Fprintln(os.Stderr, "wta sign: --v3.1 requires --lineage <old.pem>")
			os.Exit(1)
		}
		oldCert, oldKey, err := loadPEM(signing.ExpandHome(*lineagePath))
		if err != nil {
			fmt.Fprintf(os.Stderr, "wta sign: lineage: %v\n", err)
			os.Exit(1)
		}
		lineage := &apksig.Lineage{}
		if err := lineage.AddRotation(oldCert, oldKey, cert); err != nil {
			fmt.Fprintf(os.Stderr, "wta sign: lineage: %v\n", err)
			os.Exit(1)
		}
		opts.Lineage = lineage
	}

	outputPath := *out
	if outputPath == "" {
		outputPath = strings.TrimSuffix(apkPath, ".apk") + "-signed.apk"
	}

	schemesMsg := "v1+v2 (default)"
	if explicit {
		schemesMsg = fmt.Sprintf("v1=%t v2=%t v3=%t v31=%t v4=%t",
			opts.V1, opts.V2, opts.V3, opts.V31, *v4)
	}
	fmt.Fprintf(os.Stderr, "→ signing: %s\n  keystore: %s\n  schemes: %s\n  out: %s\n",
		apkPath, ksPath, schemesMsg, outputPath)

	if err := apksig.SignFile(apkPath, outputPath, opts); err != nil {
		fmt.Fprintf(os.Stderr, "wta sign: %v\n", err)
		os.Exit(1)
	}

	if *v4 {
		apk, err := os.ReadFile(outputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wta sign: v4 read: %v\n", err)
			os.Exit(1)
		}
		digest, err := apksig.ComputeV2Digest(apk)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wta sign: v4 digest: %v\n", err)
			os.Exit(1)
		}
		idsig := outputPath + ".idsig"
		if err := v4sign.SignV4(outputPath, idsig, cert, key, digest); err != nil {
			fmt.Fprintf(os.Stderr, "wta sign: v4: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("v4: %s\n", idsig)
	}

	st, _ := os.Stat(outputPath)
	fmt.Printf("[OK] signed: %s (%d bytes)\n", outputPath, st.Size())
}
