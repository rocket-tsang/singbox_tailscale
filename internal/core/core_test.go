package core

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
)

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func fixture(t *testing.T, name string, kind byte, body string) (Release, *atomic.Int32) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: kind, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(tw, body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits.Add(1); w.Write(buf.Bytes()) }))
	t.Cleanup(server.Close)
	return Release{server.URL, "package/sing-box", digest(buf.Bytes()), digest([]byte(body))}, &hits
}

func TestResolve(t *testing.T) {
	for _, v := range []string{"latest", "1.14.12", "../bad"} {
		if _, err := Resolve(v, "amd64"); err == nil {
			t.Fatal(v)
		}
	}
	if _, err := Resolve("", "386"); err == nil {
		t.Fatal("386")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		r, err := Resolve(Version, arch)
		if err != nil || len(r.binaryHash) != 64 || len(r.archiveHash) != 64 {
			t.Fatal(arch)
		}
		// 本地发布验收可提供已下载的官方包。CI 不需要联网获取内核。
		if dir := os.Getenv("SBTS_TEST_ARCHIVES"); dir != "" {
			f, err := os.Open(filepath.Join(dir, Name+"-linux-"+arch+".tar.gz"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err = copyChecked(io.Discard, f, 64<<20, r.archiveHash); err != nil {
				t.Fatal(err)
			}
			if _, err = f.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			if err = r.unpack(f, io.Discard); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestDownload(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind byte
		bad  string
	}{
		{"package/sing-box", tar.TypeReg, ""},
		{"../sing-box", tar.TypeReg, "path"},
		{"package/sing-box", tar.TypeSymlink, "link"},
		{"package/sing-box", tar.TypeReg, "archive"},
		{"package/sing-box", tar.TypeReg, "binary"},
	} {
		r, _ := fixture(t, tc.name, tc.kind, "")
		if tc.bad == "archive" {
			r.archiveHash = "bad"
		}
		if tc.bad == "binary" {
			r.binaryHash = "bad"
		}
		err := r.download(context.Background(), t.TempDir())
		if (err != nil) != (tc.bad != "") {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
	if copyChecked(io.Discard, bytes.NewBufferString("abc"), 2, digest([]byte("abc"))) == nil {
		t.Fatal("limit")
	}
}

func TestInstall(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux 文件权限和符号链接")
	}
	for _, v := range []string{Version, "0.0.0"} {
		body := "#!/bin/sh\necho sing-box version " + v + "\necho Tags: with_quic,with_tailscale,with_gvisor,with_utls\n"
		r, hits := fixture(t, "package/sing-box", tar.TypeReg, body)
		dir := t.TempDir()
		err := r.Install(context.Background(), dir)
		if v != Version {
			files, _ := os.ReadDir(dir)
			if err == nil || len(files) != 0 {
				t.Fatal("failed install left files", err, files)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if err = r.Install(context.Background(), dir); err != nil || hits.Load() != 1 {
			t.Fatal("reuse", err)
		}
		link, err := os.Readlink(filepath.Join(dir, "sing-box"))
		if err != nil || link != Name {
			t.Fatal(link, err)
		}
		if err = os.WriteFile(filepath.Join(dir, Name), []byte("changed"), 0755); err != nil {
			t.Fatal(err)
		}
		if err = r.Install(context.Background(), dir); err == nil {
			t.Fatal("unexpected overwrite")
		}
	}
}
