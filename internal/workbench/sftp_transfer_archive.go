package workbench

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/vivaui/viva/components"
	"motty/internal/i18n"
	"motty/internal/sftpclient"
	"motty/internal/sshconn"
)

// The optional "pack folder transfers as archives" pipeline. When the setting
// is on, a folder upload becomes: pack the folder into one tar.gz beside the
// temp dir, upload that single file, then unpack it on the server and remove
// the archive. A folder download is the mirror: tar the folder on the server
// (the same atomic compress command the toolbar's compress uses), download
// the one archive, then unpack it locally and remove it. Single files, links
// and Windows servers keep the plain path.

// transferPackTimeout bounds every stage of the pipeline: the server-side
// pack, the remote unpack and the local unpack. The transfer itself has the
// worker's own cancellation.
const transferPackTimeout = 30 * time.Minute

// transferExtractPlan is what happens once the archive's transfer settles.
// remote says the unpack runs on the server (an upload); otherwise it runs
// locally (a download).
type transferExtractPlan struct {
	sessionID uint32
	remote    bool
	archive   string // remote path (upload) or local path (download) of the archive
	// remoteArchive is the server side of a download: the archive the server
	// made, which must leave the server once the copy is unpacked locally.
	remoteArchive string
	directory     string // the folder the payload's name lands in, on that side
	name          string // the payload's base name, for messages and conflict checks
	tempDir       string // local staging directory to remove when done
}

// transferUploadPack is the local stage of an upload: the tar.gz of a folder,
// built off the window thread.
type transferUploadPack struct {
	sequence  uint64
	sessionID uint32
	source    string
	name      string
	remoteDir string
	tempDir   string
	archive   string
	err       error
}

// transferRemotePack is the server stage of a download: the tar.gz a command
// made on the server, ready to be queued as a download.
type transferRemotePack struct {
	sequence  uint64
	sessionID uint32
	view      *sftpView
	remoteDir string
	name      string
	archive   string
	localDir  string
	payload   string // the local folder the unpack writes into
	output    []byte
	err       error
}

// transferExtractOutcome is the finished unpack of one archive, on whichever
// side it ran.
type transferExtractOutcome struct {
	sequence  uint64
	sessionID uint32
	view      *sftpView
	remote    bool
	name      string
	target    string
	output    []byte
	err       error
	tempDir   string // local staging to remove once the outcome is taken
}

// archiveTransferEligible reports whether the pipeline can serve this view's
// session: it needs tar and gzip on the server, which a Windows host does not
// promise. A panel with no worker or no session stays on the plain path.
func (state *State) archiveTransferEligible(view *sftpView) bool {
	if !state.sftpTransferArchive || view == nil || view.worker == nil || view.local {
		return false
	}
	session, ok := state.sftpSession(view)
	return ok && session.conn != nil && session.host.System != sshconn.SystemWindows
}

// queueArchiveUpload offers a directory upload to the pipeline. It reports
// whether it took the request; the plain path runs otherwise.
func (state *State) queueArchiveUpload(view *sftpView, localPath, remoteDir, name string, recursive bool) bool {
	if !state.archiveTransferEligible(view) || !recursive {
		return false
	}
	if info, err := os.Lstat(localPath); err != nil || !info.IsDir() {
		return false
	}
	session, _ := state.sftpSession(view)
	view.transferArchiveSeq++
	sequence := view.transferArchiveSeq
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.Tools.CompressRunningFmt, name)}
	view.errorText = ""
	results, notify := make(chan transferUploadPack, 1), state.notifyForView(session, view)
	view.transferUploadPacks = results
	go func() {
		archive, tempDir, err := packLocalDirectory(localPath)
		results <- transferUploadPack{
			sequence: sequence, sessionID: session.ID, source: localPath, name: name,
			remoteDir: remoteDir, tempDir: tempDir, archive: archive, err: err,
		}
		notify()
	}()
	return true
}

// transferArchiveName is the archive a folder transfer travels as: hidden, so
// a listing does not offer it to anything but the pipeline that made it.
func transferArchiveName(name string, sequence uint64) string {
	return fmt.Sprintf(".motty-transfer.%s.%d.tar.gz", name, sequence)
}

// pumpTransferUploadPacks takes the finished local pack of an upload and
// queues the archive as the transfer, registering the unpack that follows.
func (state *State) pumpTransferUploadPacks(session *Session, view *sftpView) {
	if view.transferUploadPacks == nil {
		return
	}
	select {
	case pack := <-view.transferUploadPacks:
		view.transferUploadPacks = nil
		state.queuePackedUpload(session, view, pack)
	default:
	}
}

func (state *State) queuePackedUpload(session *Session, view *sftpView, pack transferUploadPack) {
	if session == nil || session.ID != pack.sessionID || session.files != view || pack.sequence != view.transferArchiveSeq {
		os.RemoveAll(pack.tempDir)
		return
	}
	if pack.err != nil {
		view.status = sftpStatus{}
		state.fileOpenPathReason(view.detached, state.messages.Tools.CompressFailedTitle, state.messages.Tools.CompressFailedFmt, pack.source, firstLines(pack.err.Error(), 3), components.ToastError)
		return
	}
	remotePath := path.Join(pack.remoteDir, transferArchiveName(pack.name, pack.sequence))
	id, queued := view.worker.QueueUpload(pack.archive, remotePath, false, sftpclient.ExistingFail)
	if !queued {
		os.RemoveAll(pack.tempDir)
		view.errorText = state.messages.SFTPUnavailable
		return
	}
	if view.transferExtracts == nil {
		view.transferExtracts = make(map[uint64]transferExtractPlan)
	}
	view.transferExtracts[id] = transferExtractPlan{
		sessionID: pack.sessionID, remote: true, archive: remotePath,
		directory: pack.remoteDir, name: pack.name, tempDir: pack.tempDir,
	}
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.SFTPQueuedFmt, path.Base(remotePath))}
	view.errorText = ""
	state.transfers.host = nil
	state.openTransferCenterForQueued()
	state.refreshSFTPTransfers(view)
}

// queueArchiveDownload offers a directory download to the pipeline. It
// reports whether it took the request.
func (state *State) queueArchiveDownload(request sftpDownloadRequest) bool {
	view := request.view
	if !state.archiveTransferEligible(view) || !request.entry.IsDir() || request.entry.IsLink() {
		return false
	}
	session, _ := state.sftpSession(view)
	name := request.entry.Name
	archive := path.Join(request.remoteDir, transferArchiveName(name, view.transferArchiveSeq+1))
	command := compressCommand(request.remoteDir, []string{name}, archive)
	if command == "" {
		return false
	}
	view.transferArchiveSeq++
	sequence := view.transferArchiveSeq
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.Tools.CompressRunningFmt, name)}
	view.errorText = ""
	results, notify := make(chan transferRemotePack, 1), state.notifyForView(session, view)
	view.transferRemotePacks = results
	connection := view.fileConnection(session)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), transferPackTimeout)
		defer cancel()
		output, err := connection.RunCommand(ctx, command, maxExtractOutput)
		results <- transferRemotePack{
			sequence: sequence, sessionID: session.ID, view: view, remoteDir: request.remoteDir,
			name: name, archive: archive, payload: filepath.Dir(request.localPath), output: output, err: err,
		}
		notify()
	}()
	return true
}

// pumpTransferRemotePacks takes the server's finished archive of a download
// and queues the archive as the transfer, registering the local unpack.
func (state *State) pumpTransferRemotePacks(session *Session, view *sftpView) {
	if view.transferRemotePacks == nil {
		return
	}
	select {
	case pack := <-view.transferRemotePacks:
		view.transferRemotePacks = nil
		state.queuePackedDownload(session, view, pack)
	default:
	}
}

func (state *State) queuePackedDownload(session *Session, view *sftpView, pack transferRemotePack) {
	if session == nil || session.ID != pack.sessionID || pack.view != view || pack.sequence != view.transferArchiveSeq {
		return
	}
	if pack.err != nil {
		view.status = sftpStatus{}
		reason := archiveCommandReason(state.messages.Tools, pack.output, pack.err, pack.remoteDir, pack.name, pack.archive)
		state.fileOpenPathReason(view.detached, state.messages.Tools.CompressFailedTitle, state.messages.Tools.CompressFailedFmt, path.Join(pack.remoteDir, pack.name), reason, components.ToastError)
		return
	}
	localDir, err := os.MkdirTemp("", "motty-download")
	if err != nil {
		view.errorText = fmt.Sprintf(state.messages.SFTPErrorFmt, err)
		return
	}
	localPath := filepath.Join(localDir, path.Base(pack.archive))
	id, queued := view.worker.QueueDownload(pack.archive, localPath, false, sftpclient.ExistingFail)
	if !queued {
		os.RemoveAll(localDir)
		view.errorText = state.messages.SFTPUnavailable
		return
	}
	if view.transferExtracts == nil {
		view.transferExtracts = make(map[uint64]transferExtractPlan)
	}
	view.transferExtracts[id] = transferExtractPlan{
		sessionID: pack.sessionID, remote: false, archive: localPath,
		remoteArchive: pack.archive, directory: pack.payload, name: pack.name, tempDir: localDir,
	}
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.SFTPQueuedFmt, pack.name)}
	view.errorText = ""
	state.transfers.host = nil
	state.openTransferCenterForQueued()
	state.refreshSFTPTransfers(view)
}

// settleTransferExtract runs when a pipeline transfer settles: a completed
// archive unpacks on its side; anything else cleans up after itself.
func (state *State) settleTransferExtract(view *sftpView, snapshot sftpclient.TransferSnapshot) {
	plan, ok := view.transferExtracts[snapshot.ID]
	if !ok {
		return
	}
	delete(view.transferExtracts, snapshot.ID)
	if plan.remote && plan.tempDir != "" {
		// The upload has read the local archive; its staging dir can go now.
		os.RemoveAll(plan.tempDir)
	}
	if snapshot.State != sftpclient.TransferCompleted {
		state.abandonTransferExtract(view, plan)
		return
	}
	if plan.remote {
		state.startRemoteTransferExtract(view, plan)
		return
	}
	// The download is complete: the local unpack follows, and the server's
	// archive is of no further use to anyone.
	state.removeRemoteArchive(view, plan.remoteArchive)
	state.startLocalTransferExtract(view, plan)
}

// removeRemoteArchive deletes a finished download's server archive, without
// waiting for an answer: the listing will not show it again either way.
func (state *State) removeRemoteArchive(view *sftpView, archive string) {
	if archive == "" || view.worker == nil {
		return
	}
	session, ok := state.sftpSession(view)
	if !ok || session.conn == nil {
		return
	}
	connection := view.fileConnection(session)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		connection.RunCommand(ctx, "rm -f -- "+shellQuote(archive), maxExtractOutput)
	}()
}

// abandonTransferExtract removes what a failed or canceled transfer left:
// the server's archive of an upload, the local staging of a download, and
// the download's server-side archive.
func (state *State) abandonTransferExtract(view *sftpView, plan transferExtractPlan) {
	if plan.tempDir != "" {
		os.RemoveAll(plan.tempDir)
	}
	state.removeRemoteArchive(view, plan.remoteArchive)
	state.removeRemoteArchive(view, plan.archive)
}

// startRemoteTransferExtract unpacks an uploaded archive on the server.
func (state *State) startRemoteTransferExtract(view *sftpView, plan transferExtractPlan) {
	session, ok := state.sftpSession(view)
	if !ok || session.conn == nil {
		return
	}
	view.transferArchiveSeq++
	sequence := view.transferArchiveSeq
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.Tools.ExtractRunningFmt, plan.name)}
	results, notify := make(chan transferExtractOutcome, 1), state.notifyForView(session, view)
	view.transferExtractOutcomes = results
	command := transferExtractCommand(plan.archive, plan.directory, plan.name)
	connection := view.fileConnection(session)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), transferPackTimeout)
		defer cancel()
		output, err := connection.RunCommand(ctx, command, maxExtractOutput)
		results <- transferExtractOutcome{
			sequence: sequence, sessionID: plan.sessionID, view: view, remote: true,
			name: plan.name, target: path.Join(plan.directory, plan.name), output: output, err: err,
		}
		notify()
	}()
}

// startLocalTransferExtract unpacks a downloaded archive on this computer.
func (state *State) startLocalTransferExtract(view *sftpView, plan transferExtractPlan) {
	session, ok := state.sftpSession(view)
	if !ok {
		os.RemoveAll(plan.tempDir)
		return
	}
	view.transferArchiveSeq++
	sequence := view.transferArchiveSeq
	view.status = sftpStatus{text: fmt.Sprintf(state.messages.Tools.ExtractRunningFmt, plan.name)}
	results, notify := make(chan transferExtractOutcome, 1), state.notifyForView(session, view)
	view.transferExtractOutcomes = results
	go func() {
		err := extractLocalArchive(plan.archive, plan.directory)
		results <- transferExtractOutcome{
			sequence: sequence, sessionID: plan.sessionID, view: view, remote: false,
			name: plan.name, target: filepath.Join(plan.directory, plan.name), err: err,
			tempDir: plan.tempDir,
		}
		notify()
	}()
}

// pumpTransferExtractOutcomes takes a finished unpack and reports it.
func (state *State) pumpTransferExtractOutcomes(session *Session, view *sftpView) {
	if view.transferExtractOutcomes == nil {
		return
	}
	select {
	case outcome := <-view.transferExtractOutcomes:
		view.transferExtractOutcomes = nil
		state.finishTransferExtract(session, view, outcome)
	default:
	}
}

func (state *State) finishTransferExtract(session *Session, view *sftpView, outcome transferExtractOutcome) {
	if session == nil || session.ID != outcome.sessionID || outcome.view != view || outcome.sequence != view.transferArchiveSeq {
		if outcome.tempDir != "" {
			os.RemoveAll(outcome.tempDir)
		}
		return
	}
	if outcome.tempDir != "" {
		os.RemoveAll(outcome.tempDir)
	}
	view.status = sftpStatus{}
	if outcome.err != nil {
		if errors.Is(outcome.err, context.Canceled) {
			state.fileOpenNotice(view.detached, state.messages.SFTPCanceled, fmt.Sprintf(state.messages.Tools.ArchiveCanceledFmt, outcome.target), components.ToastInfo)
			return
		}
		reason := outcome.err.Error()
		if outcome.remote {
			reason = archiveCommandReason(state.messages.Tools, outcome.output, outcome.err, path.Dir(outcome.target), outcome.name, outcome.target)
		}
		title, format := state.messages.Tools.ExtractFailedTitle, state.messages.Tools.ExtractFailedFmt
		state.fileOpenPathReason(view.detached, title, format, outcome.target, firstLines(reason, 3), components.ToastError)
		return
	}
	view.forgetListings()
	view.refreshStatus = sftpStatus{text: fmt.Sprintf(state.messages.Tools.ExtractDoneFmt, outcome.name, outcome.name)}
	if outcome.remote && view.path == path.Dir(outcome.target) {
		state.listSFTP(view, view.path)
	} else {
		view.status = view.refreshStatus
		view.refreshStatus = sftpStatus{}
	}
}

// archiveCommandReason turns a failed server command's output into the
// message the archive flows already use, so the pipeline's failures read the
// same as the toolbar's.
func archiveCommandReason(m i18n.ToolsMessages, output []byte, err error, directory, source, target string) string {
	reason := strings.TrimSpace(string(output))
	switch {
	case strings.Contains(reason, archiveMissingTool):
		_, tool, _ := strings.Cut(reason, archiveMissingTool)
		tool, _, _ = strings.Cut(tool, "\n")
		return fmt.Sprintf(m.ArchiveToolMissingFmt, strings.TrimSpace(tool))
	case strings.Contains(reason, archiveExists):
		return fmt.Sprintf(m.ArchiveDestinationExistsFmt, target)
	case reason == "":
		return err.Error()
	}
	return reason
}

// transferExtractCommand unpacks an uploaded archive on the server and
// removes it, refusing to touch a payload that is already there.
func transferExtractCommand(archive, directory, name string) string {
	payload := shellQuote(path.Join(directory, name))
	return "( " + archiveToolCheck("tar") + archiveToolCheck("gzip") + archiveUTF8Locale() +
		"if [ -e " + payload + " ] || [ -L " + payload + " ]; then printf '%s\\n' " +
		shellQuote(archiveExists) + "; exit 17; fi; " +
		"cd -- " + shellQuote(directory) + " || exit; " +
		"status=0; tar -xzf " + shellQuote(archive) + " -- " + shellQuote(name) + " || status=$?; " +
		"rm -f -- " + shellQuote(archive) + "; exit $status ) 2>&1"
}

// packLocalDirectory writes one tar.gz of the folder into a staging directory
// beside it, with every entry named after the folder's own base name so both
// ends unpack it the same way. It returns the archive's path and the staging
// directory to remove when the pipeline is done.
func packLocalDirectory(source string) (archive, staging string, err error) {
	staging, err = os.MkdirTemp("", "motty-upload")
	if err != nil {
		return "", "", err
	}
	name := filepath.Base(filepath.Clean(source))
	archive = filepath.Join(staging, name+".tar.gz")
	file, err := os.Create(archive)
	if err != nil {
		os.RemoveAll(staging)
		return "", "", err
	}
	defer file.Close()
	compressed := gzip.NewWriter(file)
	defer compressed.Close()
	writer := tar.NewWriter(compressed)
	defer writer.Close()
	base := filepath.Clean(source)
	err = filepath.WalkDir(base, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(base, current)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(current)
			if err != nil {
				return err
			}
			header.Typeflag = tar.TypeSymlink
			header.Linkname = filepath.ToSlash(target)
			header.Size = 0
		} else if !info.Mode().IsRegular() {
			return nil // sockets, devices and fifos do not travel
		}
		header.Name = path.Join(name, filepath.ToSlash(relative))
		header.ModTime = info.ModTime()
		if err := writer.WriteHeader(header); err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg || info.Size() == 0 {
			return nil
		}
		opened, err := os.Open(current)
		if err != nil {
			return err
		}
		defer opened.Close()
		_, err = io.Copy(writer, opened)
		return err
	})
	if err != nil {
		os.RemoveAll(staging)
		return "", "", err
	}
	return archive, staging, nil
}

// extractLocalArchive unpacks a tar.gz into destination, refusing any entry
// whose name could reach outside it. The archive's entries carry the payload's
// base name, so the payload lands at destination/name.
func extractLocalArchive(archive, destination string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		clean, err := safeArchiveEntry(header.Name)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, clean)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode).Perm()); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(header.Linkname, target); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := writeArchiveFile(target, os.FileMode(header.Mode).Perm(), reader); err != nil {
				return err
			}
		default:
			return fmt.Errorf("sftp: archive entry %q is not a file, directory or link", header.Name)
		}
		if !header.ModTime.IsZero() {
			os.Chtimes(target, header.ModTime, header.ModTime)
		}
	}
}

// safeArchiveEntry keeps an archive member inside its destination: no
// absolute paths, no parent steps, no empty names.
func safeArchiveEntry(name string) (string, error) {
	name = path.Clean(strings.TrimPrefix(strings.TrimPrefix(name, "/"), "./"))
	if name == "" || name == "." || strings.HasPrefix(name, "../") || name == ".." {
		return "", fmt.Errorf("sftp: archive entry %q escapes its destination", name)
	}
	return name, nil
}

func writeArchiveFile(target string, perm os.FileMode, reader io.Reader) error {
	if _, err := os.Lstat(target); err == nil {
		os.Remove(target)
	}
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(file, reader)
	return err
}
