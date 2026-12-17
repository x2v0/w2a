package main

import (
	"flag"
	"path/filepath"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdRebuild(args []string) {
	fs := flag.NewFlagSet("rebuild", flag.ExitOnError)
	out := fs.String("o", "", "output APK (default: <apk>.rebuild.apk)")
	keystore := fs.String("ks", "", "keystore (.p12 / .jks / .pem)")
	apktool := fs.Bool("apktool", true, "use apktool (smali) instead of javajive+javac+d8 (Java)")
	java := fs.Bool("java", false, "use javajive+javac+d8 (Java; requires ANDROID_HOME)")
	ksPass := fs.String("ks-pass", "", "keystore password")
	keyPass := fs.String("key-pass", "", "key password")
	alias := fs.String("alias", "", "key alias")
	// Prescan флагов, так как Go flag останавливается на первом не-флаге (apk)
	var preOut, preKs, preKsPass, preKeyPass, preAlias string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-o", "--o":
			if i+1 < len(args) { preOut = args[i+1]; i++ }
		case "-ks", "--ks":
			if i+1 < len(args) { preKs = args[i+1]; i++ }
		case "-ks-pass", "--ks-pass":
			if i+1 < len(args) { preKsPass = args[i+1]; i++ }
		case "-key-pass", "--key-pass":
			if i+1 < len(args) { preKeyPass = args[i+1]; i++ }
		case "-alias", "--alias":
			if i+1 < len(args) { preAlias = args[i+1]; i++ }
		}
	}
	fs.Parse(args)
	if *out == "" && preOut != "" { *out = preOut }
	if *keystore == "" && preKs != "" { *keystore = preKs }
	if *ksPass == "" && preKsPass != "" { *ksPass = preKsPass }
	if *keyPass == "" && preKeyPass != "" { *keyPass = preKeyPass }
	if *alias == "" && preAlias != "" { *alias = preAlias }
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: wta rebuild <apk> -o out.apk [-ks keystore.p12]")
		os.Exit(2)
	}

	inApk := fs.Arg(0)
	if *out == "" {
		*out = inApk + ".rebuild.apk"
	}

	if *apktool && !*java {
		cmdD := exec.Command("apktool", "d", "-f", "-o", filepath.Join(os.TempDir(), "wta-rebuild-apktool"), inApk)
		cmdD.Stdout, cmdD.Stderr = os.Stdout, os.Stderr
		if err := cmdD.Run(); err != nil { die(fmt.Errorf("apktool d: %w", err)) }
		cmdB := exec.Command("apktool", "b", filepath.Join(os.TempDir(), "wta-rebuild-apktool"), "-o", *out)
		cmdB.Stdout, cmdB.Stderr = os.Stdout, os.Stderr
		if err := cmdB.Run(); err != nil { die(fmt.Errorf("apktool b: %w", err)) }
		if *keystore != "" {
			cmdS := exec.Command("apksigner", "sign", "--ks", *keystore, "--out", *out, *out)
			cmdS.Stdout, cmdS.Stderr = os.Stdout, os.Stderr
			if err := cmdS.Run(); err != nil { die(fmt.Errorf("apksigner: %w", err)) }
		}
		fmt.Println("rebuild (apktool): OK", *out)
		return
	}
	tmpDir := filepath.Join(os.TempDir(), "wta_rebuild_"+filepath.Base(inApk))
	os.RemoveAll(tmpDir)
	defer os.RemoveAll(tmpDir)

	// 1. Декомпилируем
	fmt.Println("[1/5] Decompiling...")
	cmdDec := exec.Command("javajive", "decompile", "-o", tmpDir, inApk)
	cmdDec.Stdout, cmdDec.Stderr = os.Stdout, os.Stderr
	if err := cmdDec.Run(); err != nil {
		die(fmt.Errorf("decompile: %w", err))
	}

	// 2. Компилируем Java
	fmt.Println("[2/5] Compiling Java...")
	var javaFiles []string
	filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(path, ".java") {
			javaFiles = append(javaFiles, path)
		}
		return nil
	})
	if len(javaFiles) == 0 {
		die(fmt.Errorf("no .java files found in %s", tmpDir))
	}

	androidJar := os.Getenv("ANDROID_HOME") + "/platforms/android-36/android.jar"
	if _, err := os.Stat(androidJar); err != nil {
		die(fmt.Errorf("android.jar not found: %s", androidJar))
	}

	classesDir := filepath.Join(tmpDir, "classes")
	os.MkdirAll(classesDir, 0755)
	cmdCompile := exec.Command("javac", append([]string{"-cp", androidJar, "-d", classesDir}, javaFiles...)...)
	cmdCompile.Stdout, cmdCompile.Stderr = os.Stdout, os.Stderr
	if err := cmdCompile.Run(); err != nil {
		die(fmt.Errorf("javac: %w", err))
	}

	// 3. Собираем DEX
	fmt.Println("[3/5] Creating DEX...")
	var classFiles []string
	filepath.Walk(classesDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(path, ".class") {
			classFiles = append(classFiles, path)
		}
		return nil
	})
	d8Jar := os.Getenv("ANDROID_HOME") + "/build-tools/36.0.0/lib/d8.jar"
	if _, err := os.Stat(d8Jar); err != nil {
		die(fmt.Errorf("d8.jar not found: %s", d8Jar))
	}
	d8Args := append([]string{"-cp", d8Jar, "com.android.tools.r8.D8", "--lib", androidJar, "--output", classesDir}, classFiles...)
	cmdD8 := exec.Command("java", d8Args...)
	cmdD8.Stdout, cmdD8.Stderr = os.Stdout, os.Stderr
	if err := cmdD8.Run(); err != nil {
		die(fmt.Errorf("d8: %w", err))
	}

	dexPath := filepath.Join(classesDir, "classes.dex")
	if _, err := os.Stat(dexPath); err != nil {
		die(fmt.Errorf("classes.dex not found: %s", dexPath))
	}

	// 4. Пересобираем APK через internal/apk
	fmt.Println("[4/5] Replacing classes.dex in APK...")
	a, err := apk.LoadAPK(inApk)
	if err != nil {
		die(fmt.Errorf("load apk: %w", err))
	}

	newDex, err := os.ReadFile(dexPath)
	if err != nil {
		die(fmt.Errorf("read dex: %w", err))
	}

	// Удаляем старый DEX (все classes*.dex) и добавляем новый
	for _, entry := range a.Archive.Entries {
		if strings.HasPrefix(entry.Name, "classes") && strings.HasSuffix(entry.Name, ".dex") {
			a.Archive.Remove(entry.Name)
		}
	}
	a.Archive.ReplaceDeflated("classes.dex", newDex)

	if err := a.SaveAPK(*out); err != nil {
		die(fmt.Errorf("save apk: %w", err))
	}

	// 5. Подпись
	fmt.Println("[5/5] Signing...")
	if *keystore != "" {
		signArgs := []string{"--ks", *keystore, "--out", *out, "--ks-pass", "pass:" + *ksPass}
		if *keyPass != "" { signArgs = append(signArgs, "--key-pass", "pass:"+*keyPass) }
		if *alias != "" { signArgs = append(signArgs, "--ks-key-alias", *alias) }
		signArgs = append(signArgs, *out)
		cmdSign := exec.Command("apksigner", append([]string{"sign"}, signArgs...)...)
		cmdSign.Stdout, cmdSign.Stderr = os.Stdout, os.Stderr
		if err := cmdSign.Run(); err != nil {
			die(fmt.Errorf("apksigner: %w", err))
		}
		fmt.Println("Signed:", *out)
	} else {
		fmt.Println("No keystore provided, output is unsigned.")
	}
}

