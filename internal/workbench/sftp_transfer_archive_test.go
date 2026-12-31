// Copyright 2026 RebelEcho. Modifications licensed under Apache-2.0.
// See the repository LICENSE and NOTICE for the upstream terms.

package workbench

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"motty/internal/i18n"
	"motty/internal/sftpclient"
	"motty/internal/sshconn"
)

func TestPackAndExtractLocalArchiveRoundTrip(t *testing.T) {
	source := t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "site", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "site", "index.html"), []byte("<h1>hello</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "site", "nested", "data.bin"), []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "site", "plain"), []byte("readonly"), 0o444); err != nil {
		t.Fatal(err)
	}
	archive, staging, err := packLocalDirectory(filepath.Join(source, "site"))
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(staging)
	if filepath.Base(archive) != "site.tar.gz" {
		t.Fatalf("archive name = %q", filepath.Base(archive))
	}
	destination := t.TempDir()
	if err := extractLocalArchive(archive, destination); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filepath.Join(destination, "site", "index.html"))
	if err != nil || string(contents) != "<h1>hello</h1>" {
		t.Fatalf("index.html = %q, %v", contents, err)
	}
	contents, err = os.ReadFile(filepath.Join(destination, "site", "nested", "data.bin"))
	if err != nil || string(contents) != "payload" {
		t.Fatalf("data.bin = %q, %v", contents, err)
	}
	info, err := os.Stat(filepath.Join(destination, "site", "plain"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o444 {
		t.Fatalf("plain mode = %v", info.Mode().Perm())
	}
}

func TestPackLocalArchiveKeepsSymlinks(t *testing.T) {
	if skipSymlinkPrivileges(t) {
		return
	}
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "site", "real"), []byte("real"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(source, "site", "alias")); err != nil {
		t.Fatal(err)
	}
	archive, staging, err := packLocalDirectory(filepath.Join(source, "site"))
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(staging)
	destination := t.TempDir()
	if err := extractLocalArchive(archive, destination); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(filepath.Join(destination, "site", "alias"))
	if err != nil || target != "real" {
		t.Fatalf("alias = %q, %v", target, err)
	}
}

func skipSymlinkPrivileges(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.Symlink("x", filepath.Join(dir, "probe")); err != nil {
		t.Skipf("symlinks are unavailable here: %v", err)
		return true
	}
	return false
}

func TestSafeArchiveEntryRejectsEscapes(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../escape", "a/../../escape", "a/../.."} {
		if _, err := safeArchiveEntry(name); err == nil {
			t.Fatalf("entry %q was accepted", name)
		}
	}
	if clean, err := safeArchiveEntry("/absolute"); err != nil || clean != "absolute" {
		t.Fatalf("absolute entry = %q, %v; it must be confined, not rejected", clean, err)
	}
	for _, name := range []string{"site", "site/nested/file", "site/a/../b"} {
		clean, err := safeArchiveEntry(name)
		if err != nil {
			t.Fatalf("entry %q was rejected: %v", name, err)
		}
		if strings.Contains(clean, "..") {
			t.Fatalf("entry %q cleaned to %q", name, clean)
		}
	}
}

func TestTransferExtractCommandGuardsDestinationAndCleansUp(t *testing.T) {
	command := transferExtractCommand("/home/test/.motty-transfer.docs.1.tar.gz", "/home/test", "docs")
	for _, wanted := range []string{
		"command -v 'tar'", "command -v 'gzip'",
		archiveExists,
		"/home/test/docs",
		"tar -xzf '/home/test/.motty-transfer.docs.1.tar.gz' -- 'docs'",
		"rm -f -- '/home/test/.motty-transfer.docs.1.tar.gz'",
	} {
		if !strings.Contains(command, wanted) {
			t.Fatalf("command %s\nlacks %q", command, wanted)
		}
	}
}

func TestFilesSettingsPaintAndToggleTransferArchive(t *testing.T) {
	_, options := newWorld(t)
	state := newTestState(t, options)
	if state.sftpTransferArchive {
		t.Fatal("the pipeline must start off")
	}
	state.clickFilesSettings(hitSettingsTransferArchive)
	if !state.sftpTransferArchive {
		t.Fatal("the toggle did not switch the pipeline on")
	}
	restored := newTestState(t, options)
	if !restored.sftpTransferArchive {
		t.Fatal("the pipeline preference did not survive a restart")
	}
}

func TestFolderUploadTravelsAsOneArchiveAndUnpacksOnTheServer(t *testing.T) {
	state, session, fake, remote := openTestSFTP(t)
	state.sftpTransferArchive = true
	local := t.TempDir()
	if err := os.MkdirAll(filepath.Join(local, "site"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "site", "index.html"), []byte("<h1>hello</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	var commands []string
	fake.runCommand = func(_ context.Context, cmd string, _ int) ([]byte, error) {
		commands = append(commands, cmd)
		return nil, nil
	}
	fake.mu.Unlock()
	state.queueSFTPUploadTo(session.files, filepath.Join(local, "site"), true, session.files.path)
	deadline := time.Now().Add(waitBudget())
	var archivePath string
	for time.Now().Before(deadline) {
		state.Wake()
		remote.mu.Lock()
		for name := range remote.files {
			if strings.HasPrefix(name, "/home/test/.motty-transfer.site.") {
				archivePath = name
			}
		}
		remote.mu.Unlock()
		if archivePath != "" {
			break
		}
	}
	if archivePath == "" {
		t.Fatal("the folder did not travel as one archive")
	}
	var extracted bool
	for time.Now().Before(deadline) {
		state.Wake()
		fake.mu.Lock()
		for _, cmd := range commands {
			if strings.Contains(cmd, "tar -xzf '"+archivePath+"'") && strings.Contains(cmd, "-- 'site'") {
				extracted = true
			}
		}
		fake.mu.Unlock()
		if extracted {
			break
		}
	}
	if !extracted {
		t.Fatalf("the archive was not unpacked on the server; commands = %v", commands)
	}
}

func TestFolderDownloadTravelsAsOneArchiveAndUnpacksLocally(t *testing.T) {
	state, session, fake, remote := openTestSFTP(t)
	state.sftpTransferArchive = true
	// The server side of the pipeline: the compress command arrives, and the
	// archive it promises is what the download then reads.
	packed, staging, err := packLocalDirectory(mustMakeDownloadSource(t))
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(staging)
	payload, err := os.ReadFile(packed)
	if err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	var commands []string
	fake.runCommand = func(_ context.Context, cmd string, _ int) ([]byte, error) {
		commands = append(commands, cmd)
		if !strings.Contains(cmd, "tar -czf") {
			return nil, nil
		}
		remote.mu.Lock()
		remote.files["/home/test/.motty-transfer.docs.1.tar.gz"] = payload
		remote.entries["/home/test"] = append(remote.entries["/home/test"],
			workbenchFileInfo{name: ".motty-transfer.docs.1.tar.gz", size: int64(len(payload)), mode: 0o644, when: time.Now()})
		remote.mu.Unlock()
		return nil, nil
	}
	fake.mu.Unlock()
	destination := t.TempDir()
	session.files.transferArchiveSeq = 0 // the archive name the fake publishes
	request := sftpDownloadRequest{
		view: session.files, remoteDir: "/home/test", localPath: filepath.Join(destination, "docs"),
		entry: directoryEntry("docs"),
	}
	if !state.queueArchiveDownload(request) {
		t.Fatal("the pipeline did not take the folder download")
	}
	deadline := time.Now().Add(waitBudget())
	for time.Now().Before(deadline) {
		state.Wake()
		if contents, err := os.ReadFile(filepath.Join(destination, "docs", "guide.md")); err == nil && string(contents) == "guide\n" {
			// The server's archive must leave the server once it is unpacked.
			fake.mu.Lock()
			for _, cmd := range commands {
				if strings.Contains(cmd, "rm -f -- '/home/test/.motty-transfer.docs.1.tar.gz'") {
					fake.mu.Unlock()
					return
				}
			}
			fake.mu.Unlock()
		}
	}
	t.Fatal("the archive was not unpacked locally or the server archive was not removed")
}

func mustMakeDownloadSource(t *testing.T) string {
	t.Helper()
	source := t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "docs", "guide.md"), []byte("guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(source, "docs")
}

func directoryEntry(name string) sftpclient.Entry {
	return sftpclient.Entry{Name: name, Mode: os.ModeDir | 0o755, ModTime: time.Unix(1_700_000_000, 0)}
}

func TestArchiveTransferSkipsWindowsHostsAndSingleFiles(t *testing.T) {
	state, session, _, _ := openTestSFTP(t)
	state.sftpTransferArchive = true
	if !state.archiveTransferEligible(session.files) {
		t.Fatal("the test host must be a unix-like system for the pipeline")
	}
	saved := session.host.System
	session.host.System = sshconn.SystemWindows
	if state.archiveTransferEligible(session.files) {
		t.Fatal("a Windows host must keep the plain path")
	}
	session.host.System = saved
	state.sftpTransferArchive = false
	if state.archiveTransferEligible(session.files) {
		t.Fatal("the pipeline must stay off until it is switched on")
	}
	file := filepath.Join(t.TempDir(), "one.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	state.sftpTransferArchive = true
	if state.queueArchiveUpload(session.files, file, "/home/test", "one.txt", false) {
		t.Fatal("a single file must not enter the pipeline")
	}
}

func TestTransferArchiveSettingIsSearchedAndTranslated(t *testing.T) {
	_, options := newWorld(t)
	state := newTestState(t, options)
	if state.messages.Tools.FilesTransferCompress == "" || state.messages.Tools.FilesTransferCompressDescription == "" {
		t.Fatal("the default catalog has no transfer-archive strings")
	}
	state.setLanguage(i18n.Chinese)
	if state.messages.Tools.FilesTransferCompress == "" || state.messages.Tools.FilesTransferCompressDescription == "" {
		t.Fatal("the Chinese catalog has no transfer-archive strings")
	}
}
