// Command build cross-compiles wifisentinel for all supported targets,
// packages launchers + docs, and writes checksums.txt. No external tools,
// no network. Runs on any OS. Outputs into -out (default dist).
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const modulePath = "github.com/Mefamex/wifisentinel"

type target struct {
	goos   string
	goarch string
}

func main() {
	version := flag.String("version", "0.1.0", "version string")
	commit := flag.String("commit", "dev", "commit id")
	date := flag.String("date", time.Now().UTC().Format(time.RFC3339), "build date")
	outDir := flag.String("out", "dist", "output directory")
	flag.Parse()

	versionClean := strings.TrimPrefix(*version, "v")
	if versionClean == "" || versionClean == "dev" {
		versionClean = "0.1.0"
	}

	targets := []target{
		{"linux", "amd64"}, {"linux", "arm64"},
		{"windows", "amd64"}, {"windows", "arm64"},
		{"darwin", "amd64"}, {"darwin", "arm64"},
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}

	ldflags := strings.Join([]string{
		"-s -w",
		"-X " + modulePath + "/internal/buildinfo.Version=" + versionClean,
		"-X " + modulePath + "/internal/buildinfo.Commit=" + *commit,
		"-X " + modulePath + "/internal/buildinfo.Date=" + *date,
	}, " ")

	var artifacts []string
	for _, t := range targets {
		name := fmt.Sprintf("wifisentinel_%s_%s_%s", versionClean, t.goos, t.goarch)
		fmt.Println("==> building", name)

		staging, err := os.MkdirTemp("", "wifisentinel-build-*")
		if err != nil {
			fatal(err)
		}
		defer os.RemoveAll(staging)

		binName := "wifisentinel"
		if t.goos == "windows" {
			binName = "wifisentinel.exe"
		}
		binPath := filepath.Join(staging, binName)

		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", binPath, "./cmd/wifisentinel")
		cmd.Env = append(os.Environ(),
			"GOOS="+t.goos,
			"GOARCH="+t.goarch,
			"CGO_ENABLED=0",
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fatal(fmt.Errorf("build %s/%s: %w", t.goos, t.goarch, err))
		}

		bundleDir := filepath.Join(staging, "bundle")
		if err := os.MkdirAll(bundleDir, 0o755); err != nil {
			fatal(err)
		}
		copyFile(binPath, filepath.Join(bundleDir, binName), 0o755)

		for _, doc := range []string{"README.md", "README.tr.md", "LICENSE", "CHANGELOG.md", "plugin.yaml", "config.example.yaml"} {
			if data, err := os.ReadFile(doc); err == nil {
				_ = os.WriteFile(filepath.Join(bundleDir, filepath.Base(doc)), data, 0o644)
			}
		}

		switch t.goos {
		case "windows":
			if data, err := os.ReadFile("launchers/windows/wifisentinel.cmd"); err == nil {
				_ = os.WriteFile(filepath.Join(bundleDir, "wifisentinel.cmd"), data, 0o644)
			}
		case "darwin":
			if data, err := os.ReadFile("launchers/darwin/wifisentinel.command"); err == nil {
				_ = os.WriteFile(filepath.Join(bundleDir, "wifisentinel.command"), data, 0o755)
			}
		case "linux":
			if data, err := os.ReadFile("launchers/linux/wifisentinel-launcher.sh"); err == nil {
				_ = os.WriteFile(filepath.Join(bundleDir, "wifisentinel-launcher.sh"), data, 0o755)
			}
			if data, err := os.ReadFile("launchers/linux/wifisentinel.desktop"); err == nil {
				_ = os.WriteFile(filepath.Join(bundleDir, "wifisentinel.desktop"), data, 0o644)
			}
		}

		var archivePath string
		if t.goos == "windows" {
			archivePath = filepath.Join(*outDir, name+".zip")
			if err := zipDir(bundleDir, archivePath); err != nil {
				fatal(err)
			}
		} else {
			archivePath = filepath.Join(*outDir, name+".tar.gz")
			if err := tarGzDir(bundleDir, archivePath); err != nil {
				fatal(err)
			}
		}
		artifacts = append(artifacts, archivePath)
	}

	checksumsPath := filepath.Join(*outDir, "checksums.txt")
	var lines []string
	for _, path := range artifacts {
		sum, err := sha256File(path)
		if err != nil {
			fatal(err)
		}
		lines = append(lines, fmt.Sprintf("%s  %s", sum, filepath.Base(path)))
	}
	sort.Strings(lines)
	if err := os.WriteFile(checksumsPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		fatal(err)
	}

	fmt.Println("\n==> artifacts:")
	for _, p := range append(artifacts, checksumsPath) {
		fmt.Println("   ", p)
	}
}

func copyFile(src, dst string, mode os.FileMode) {
	in, err := os.Open(src)
	if err != nil {
		fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		fatal(err)
	}
	out.Close()
	_ = os.Chmod(dst, mode)
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func zipDir(srcDir, dst string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(srcDir, path)
		header, _ := zip.FileInfoHeader(info)
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate
		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
}

func tarGzDir(srcDir, dst string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	gz := gzip.NewWriter(out)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(srcDir, path)
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
