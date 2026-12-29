package importer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

var errDOC = errors.New("cannot safely convert DOC: use Linux with Bubblewrap and LibreOffice Writer or save locally as DOCX")

func readDOC(ctx context.Context, path string) ([]Block, error) {
	if runtime.GOOS != "linux" {
		return nil, errDOC
	}
	return convertDOC(ctx, path, runOffice)
}

func convertDOC(ctx context.Context, path string, run func(context.Context, string) error) ([]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errDOC
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 16<<20+1))
	if err != nil || len(data) > 16<<20 || len(data) < 512 || !bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
		return nil, errDOC
	}
	dir, err := os.MkdirTemp("", "myresume-doc-")
	if err != nil {
		return nil, errDOC
	}
	defer os.RemoveAll(dir)
	if os.WriteFile(filepath.Join(dir, "cv.doc"), data, 0600) != nil {
		return nil, errDOC
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if run(ctx, dir) != nil || ctx.Err() != nil {
		return nil, errDOC
	}
	out := filepath.Join(dir, "cv.docx")
	info, err := os.Lstat(out)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errDOC
	}
	blocks, err := readDOCX(out)
	if err != nil || os.RemoveAll(dir) != nil {
		return nil, errDOC
	}
	return blocks, nil
}

func runOffice(ctx context.Context, dir string) error {
	const settings = `<oor:items xmlns:oor="http://openoffice.org/2001/registry">
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="DisableMacrosExecution" oor:op="fuse"><value>true</value></prop></item>
<item oor:path="/org.openoffice.Office.Writer/Content/Update"><prop oor:name="Link" oor:op="fuse"><value>2</value></prop></item>
</oor:items>`
	user := filepath.Join(dir, "profile", "user")
	if err := os.MkdirAll(user, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(user, "registrymodifications.xcu"), []byte(settings), 0600); err != nil {
		return err
	}
	// Never expose home, the host network or a running office session.
	cmd := exec.CommandContext(ctx, "bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--cap-drop", "ALL",
		"--clearenv", "--setenv", "HOME", "/tmp", "--setenv", "PATH", "/usr/bin", "--setenv", "LANG", "C.UTF-8",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin",
		"--ro-bind", "/etc/libreoffice", "/etc/libreoffice", "--ro-bind", "/etc/fonts", "/etc/fonts",
		"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--bind", dir, "/work", "--chdir", "/work",
		"/usr/bin/soffice", "--headless", "--norestore", "--invisible", "-env:UserInstallation=file:///work/profile",
		"--infilter=MS Word 97", "--convert-to", "docx:Office Open XML Text", "--outdir", "/work", "/work/cv.doc")
	return cmd.Run()
}
