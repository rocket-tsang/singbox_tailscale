// Package core installs only pinned official sing-box builds.
package core

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const Version = "1.14.11"
const Directory = "/opt/sbts/bin"
const Name = "sing-box-" + Version

type Release struct {
	url, member, archiveHash, binaryHash string
}

func Resolve(version, arch string) (Release, error) {
	if version != "" && version != Version {
		return Release{}, fmt.Errorf("目前仅支持 sing-box %s，请留空或指定该版本", Version)
	}
	base := Name + "-linux-" + arch
	r := Release{url: "https://github.com/SagerNet/sing-box/releases/download/v" + Version + "/" + base + ".tar.gz", member: base + "/sing-box"}
	// 官方 Release 附件摘要和对应 tar 成员摘要。
	switch arch {
	case "amd64":
		r.archiveHash = "4ee312005becc6cdb9315508f42238d2908eac62cde895d2000aa278ec7feeec"
		r.binaryHash = "3e061edbe5b44c1d6fcaa56858ed68bd3dec500151c2d183f7788dbc130b04a5"
	case "arm64":
		r.archiveHash = "ec4d676f4f92b6f75065eb9b8e5ea9a3f4181d0624ba1517b5bebd4409bf4182"
		r.binaryHash = "c7abde4741ec364851f78105efdc369a9abc3f5cd91fb726ee26ae165ae412ef"
	default:
		return Release{}, errors.New("仅支持 Linux amd64 和 arm64")
	}
	return r, nil
}

func copyChecked(dst io.Writer, src io.Reader, limit int64, want string) error {
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, hash), io.LimitReader(src, limit+1))
	if err != nil {
		return err
	}
	if n > limit || fmt.Sprintf("%x", hash.Sum(nil)) != want {
		return errors.New("文件超限或 SHA256 校验失败")
	}
	return nil
}

func (r Release) unpack(src io.Reader, dst io.Writer) error {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(io.LimitReader(gz, 160<<20))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return errors.New("压缩包缺少 sing-box")
		}
		if err != nil {
			return err
		}
		if h.Name != r.member {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			return errors.New("内核不是普通文件")
		}
		return copyChecked(dst, tr, 128<<20, r.binaryHash)
	}
}

func (r Release) download(ctx context.Context, tmp string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("拒绝下载重定向")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("内核下载失败 HTTP %d", resp.StatusCode)
	}
	archive, err := os.Create(filepath.Join(tmp, "archive"))
	if err != nil {
		return err
	}
	defer archive.Close()
	if err = copyChecked(archive, resp.Body, 64<<20, r.archiveHash); err != nil {
		return fmt.Errorf("压缩包：%w", err)
	}
	if _, err = archive.Seek(0, 0); err != nil {
		return err
	}
	bin, err := os.OpenFile(filepath.Join(tmp, Name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = r.unpack(archive, bin)
	if err == nil {
		err = bin.Chmod(0755)
	}
	closeErr := bin.Close()
	return errors.Join(err, closeErr)
}

// Inspect 不运行本机已有程序，拒绝覆盖外部安装。
func (r Release) Inspect(dir string) (bool, error) {
	link := filepath.Join(dir, "sing-box")
	target, err := os.Readlink(link)
	if err == nil && target != Name {
		return false, errors.New("已有其他内核链接，拒绝覆盖")
	}
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("检查内核链接：%w", err)
	}
	path := filepath.Join(dir, Name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0122 != 0100 || !trustedOwner(info) {
		return false, errors.New("已有内核类型或权限异常")
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	if err = copyChecked(io.Discard, f, 128<<20, r.binaryHash); err != nil {
		return false, fmt.Errorf("已有内核：%w", err)
	}
	return true, nil
}

func verify(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if err != nil {
		return fmt.Errorf("内核自检：%w", err)
	}
	first, _, _ := strings.Cut(string(out), "\n")
	if strings.TrimSpace(first) != "sing-box version "+Version {
		return errors.New("内核版本不符")
	}
	for _, tag := range []string{"with_tailscale", "with_quic", "with_utls", "with_gvisor"} {
		if !strings.Contains(string(out), tag) {
			return fmt.Errorf("内核缺少 %s", tag)
		}
	}
	return nil
}

// Install 的调用方持有部署锁，dir 必须是受信任的系统目录。
func (r Release) Install(ctx context.Context, dir string) error {
	exists, err := r.Inspect(dir)
	if err != nil {
		return err
	}
	bin := filepath.Join(dir, Name)
	if exists {
		if err = verify(ctx, bin); err != nil {
			return err
		}
	} else {
		tmp, err := os.MkdirTemp(dir, ".install-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if err = r.download(ctx, tmp); err != nil {
			return err
		}
		candidate := filepath.Join(tmp, Name)
		if err = verify(ctx, candidate); err != nil {
			return err
		}
		if err = os.Link(candidate, bin); err != nil {
			return err
		}
	}
	link := filepath.Join(dir, "sing-box")
	if target, err := os.Readlink(link); err == nil && target == Name {
		return nil
	}
	if err = os.Symlink(Name, link); err != nil {
		if !exists {
			os.Remove(bin)
		}
		return err
	}
	return nil
}
