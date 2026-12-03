package models

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// The runtime pack (ADR 0047 §16): ONNX Runtime from NuGet, cuBLAS and
// cuDNN from NVIDIA, each an archive fetched onto the owner's machine after
// its licence is shown, the files the worker needs taken out, the archive
// abandoned as a part. Every file is checked before load_runtime.

// archiveDir holds the archives' parts while they come.
const archiveDir = "download"

// packRecord is the pack's files as checked: their size and time, so a
// check before load_runtime hashes again only a file that changed.
const packRecord = "pack.json"

// The reasons the model features are off (api.Features.Reason).
const (
	ReasonNoNVIDIA     = "no_nvidia"
	ReasonNoReading    = "no_gpu_reading"
	ReasonDriverOld    = "driver_old"
	ReasonCardOld      = "card_old"
	ReasonVCRuntime    = "vc_runtime_missing"
	minDriver          = 580 // CUDA 13 needs R580 or newer
	minComputeMajor    = 7   // and a card of compute capability 7.5 (Turing) or more
	minComputeMinor    = 5
	licencesFolderName = "licences/"
)

//go:embed licences/*.txt
var licenceTexts embed.FS

// Features says whether the model features can run here, and if not, why.
func (m *Manager) Features() api.Features {
	info, err := m.plat.GPUInfo()
	f := api.Features{Card: info.Name, Driver: info.Driver, VCMissing: append([]string{}, info.VCMissing...)}
	switch {
	case err != nil:
		f.Reason = ReasonNoReading
	case !info.NVIDIA:
		f.Reason = ReasonNoNVIDIA
	case driverMajor(info.Driver) < minDriver:
		f.Reason = ReasonDriverOld
	case info.ComputeMajor < minComputeMajor || (info.ComputeMajor == minComputeMajor && info.ComputeMinor < minComputeMinor):
		f.Reason = ReasonCardOld
	case len(info.VCMissing) > 0:
		f.Reason = ReasonVCRuntime
	default:
		f.On = true
	}
	return f
}

// driverMajor is the driver's branch, 621 of "621.01"; 0 when not known.
func driverMajor(version string) int {
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return n
}

// RuntimeParams is the load_runtime of the pack installed and ready; ok is
// false when there is none.
func (m *Manager) RuntimeParams(ctx context.Context) (c.LoadRuntimeParams, bool) {
	_, e, ok := m.readyPack(ctx)
	if !ok {
		return c.LoadRuntimeParams{}, false
	}
	return c.LoadRuntimeParams{Dir: packDir(m.rootPath(ctx), e.Version)}, true
}

// readyPack is the GPU pack's row and entry, when one is ready.
func (m *Manager) readyPack(ctx context.Context) (c.InstalledModel, CatalogueEntry, bool) {
	return m.readyRuntime(ctx, c.RoleRuntime)
}

// readyRuntime is the row and entry of the runtime of the role, when one
// is ready.
func (m *Manager) readyRuntime(ctx context.Context, role c.ModelRole) (c.InstalledModel, CatalogueEntry, bool) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return c.InstalledModel{}, CatalogueEntry{}, false
	}
	for _, row := range rows {
		if row.Role == role && row.State == c.ModelReady {
			if _, e, err := m.installed(ctx, row.ID); err == nil {
				return row, e, true
			}
		}
	}
	return c.InstalledModel{}, CatalogueEntry{}, false
}

// VerifyPack checks every file of the pack in p.Dir against its entry
// before the worker loads it: one missing, or of another size, or one
// that changed since it was checked and now hashes differently, makes the
// pack failed ("Download again"), and load_runtime is not sent. The
// supervisor calls it (worker.Supervisor.SetPackCheck).
func (m *Manager) VerifyPack(p c.LoadRuntimeParams) error {
	m.packMu.Lock()
	defer m.packMu.Unlock()
	ctx := context.Background()
	row, e, ok := m.readyPack(ctx)
	if !ok {
		return errors.New("no runtime pack is installed and ready")
	}
	bad, err := verifyPackFiles(e, p.Dir)
	if err != nil {
		m.setState(ctx, row.ID, c.ModelFailed, DetailPackFile+bad)
		return err
	}
	if built := m.workerOrt(); built != "" && e.OrtVersion != "" && !sameMinor(built, e.OrtVersion) {
		m.setState(ctx, row.ID, c.ModelFailed, DetailOrtVersion+built)
		return fmt.Errorf("the pack has ONNX Runtime %s, the worker was built against %s", e.OrtVersion, built)
	}
	return nil
}

// sameMinor says whether two versions are of one minor release, "1.32.0"
// and "1.32.1", as the worker's own check of the DLL it loads.
func sameMinor(a, b string) bool {
	minor := func(v string) string {
		parts := strings.SplitN(v, ".", 3)
		return strings.Join(parts[:min(2, len(parts))], ".")
	}
	return minor(a) == minor(b)
}

// workerOrt is the ONNX Runtime the running worker was built against, as
// its hello said; "" before one has.
func (m *Manager) workerOrt() string {
	if rt := m.runtime(); rt != nil {
		return rt.State().OrtVersion
	}
	return ""
}

// recorded is one file of the pack as last checked.
type recorded struct {
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_ns"`
	SHA256  string `json:"sha256"`
}

// verifyPackFiles checks the files, keeping the record up to date; it
// names the first file that is wrong.
func verifyPackFiles(e CatalogueEntry, dir string) (string, error) {
	rec := readRecord(dir)
	changed := false
	for _, f := range e.Files {
		for _, x := range f.Extract {
			now, err := verifyOne(x, dir, rec[x.To])
			if err != nil {
				return x.To, err
			}
			if now != rec[x.To] {
				rec[x.To], changed = now, true
			}
		}
	}
	if changed {
		return "", writeRecord(dir, rec)
	}
	return "", nil
}

// verifyOne checks one file: its size always, its hash when it changed
// since rec.
func verifyOne(x Extract, dir string, rec recorded) (recorded, error) {
	path := filepath.Join(dir, filepath.FromSlash(x.To))
	info, err := os.Stat(path)
	if err != nil {
		return rec, fmt.Errorf("%s: %w", x.To, err)
	}
	now := recorded{Size: info.Size(), ModTime: info.ModTime().UnixNano(), SHA256: x.SHA256}
	if now.Size != x.Size {
		return rec, fmt.Errorf("%s: %d bytes, the pack says %d", x.To, now.Size, x.Size)
	}
	if now == rec {
		return rec, nil
	}
	sum, _, err := hashFile(path)
	if err != nil {
		return rec, err
	}
	if sum != x.SHA256 {
		return rec, &hashError{name: x.To, want: x.SHA256, got: sum}
	}
	return now, nil
}

func readRecord(dir string) map[string]recorded {
	rec := map[string]recorded{}
	data, err := os.ReadFile(filepath.Join(dir, packRecord))
	if err == nil {
		_ = json.Unmarshal(data, &rec)
	}
	return rec
}

func writeRecord(dir string, rec map[string]recorded) error {
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, packRecord), data, 0o644)
}

// recordPack records the files just taken out and checked.
func recordPack(e CatalogueEntry, dir string) error {
	_, err := verifyPackFiles(e, dir)
	return err
}

// fetchArchive fetches an archive into its part, takes its files out and
// checks each, then abandons the part: the archive is not kept.
func fetchArchive(ctx context.Context, d *fetcher, f File, dir string) error {
	if extracted(f, dir) {
		return nil
	}
	adir := filepath.Join(dir, archiveDir)
	if err := os.MkdirAll(adir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(adir, f.Name)
	p, err := d.fetchPart(ctx, f, path)
	if err != nil {
		return err
	}
	if p == nil { // whole at its name: taken out and left, as it is not a part
		return extractFrom(path, f, dir)
	}
	if err := extractAll(p.File(), f, dir); err != nil {
		_ = p.Close()
		return err
	}
	p.Abandon()
	return nil
}

// fetchCopied fetches a runtime's plain file, a licence's text, into the
// folder its archives come into, where a file got by hand is put too, and
// copies it to its place in the runtime's folder.
func fetchCopied(ctx context.Context, d *fetcher, f File, dir string) error {
	target := filepath.Join(dir, filepath.FromSlash(f.Name))
	if ok, err := whole(f, target); ok || err != nil {
		return err
	}
	got := filepath.Join(dir, archiveDir, filepath.FromSlash(f.Name))
	if err := os.MkdirAll(filepath.Dir(got), 0o755); err != nil {
		return err
	}
	if err := d.fetch(ctx, f, got); err != nil {
		return err
	}
	return copyChecked(got, File{Name: f.Name, Size: f.Size, SHA256: f.SHA256}, target)
}

// copyChecked copies the file at from to target through its part,
// checked against f.
func copyChecked(from string, f File, target string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	p, err := newPart(target)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(p.File(), h), src)
	if err != nil {
		p.Abandon()
		return err
	}
	if sum := hex.EncodeToString(h.Sum(nil)); n != f.Size || sum != f.SHA256 {
		p.Abandon()
		return &hashError{name: f.Name, want: f.SHA256, got: sum}
	}
	return p.Finish()
}

func extractFrom(path string, f File, dir string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return extractAll(file, f, dir)
}

// extractAll takes the archive's files out into dir.
func extractAll(r io.ReaderAt, f File, dir string) error {
	zr, err := zip.NewReader(r, f.Size)
	if err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	for _, x := range f.Extract {
		if err := extractOne(zr, x, dir); err != nil {
			return err
		}
	}
	return nil
}

// extractOne writes one file through its part and checks it.
func extractOne(zr *zip.Reader, x Extract, dir string) error {
	target := filepath.Join(dir, filepath.FromSlash(x.To))
	if ok, err := whole(File{Name: x.To, Size: x.Size, SHA256: x.SHA256}, target); ok || err != nil {
		return err
	}
	zf, err := zr.Open(x.From)
	if err != nil {
		return fmt.Errorf("%s: %w", x.From, err)
	}
	defer zf.Close()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	p, err := newPart(target)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(p.File(), h), zf)
	if err != nil {
		p.Abandon()
		return err
	}
	if sum := hex.EncodeToString(h.Sum(nil)); n != x.Size || sum != x.SHA256 {
		p.Abandon()
		return &hashError{name: x.To, want: x.SHA256, got: sum}
	}
	return p.Finish()
}

// extracted says whether every file of the archive is in dir and right:
// hashed again unless the record has it as it is. Each file found right is
// recorded at once, so the checks of room and the retries of a download
// that stops part way hash it only once.
func extracted(f File, dir string) bool {
	rec := readRecord(dir)
	ok, changed := true, false
	for _, x := range f.Extract {
		now, err := verifyOne(x, dir, rec[x.To])
		if err != nil {
			ok = false
			continue
		}
		if now != rec[x.To] {
			rec[x.To], changed = now, true
		}
	}
	if changed {
		if err := writeRecord(dir, rec); err != nil {
			log.Printf("models: the pack's record: %v", err)
		}
	}
	return ok
}

func extractSize(f File) int64 {
	var n int64
	for _, x := range f.Extract {
		n += x.Size
	}
	return n
}

// writeLicences writes the licence texts the app holds itself (Apache-2.0)
// into the model's folder, for About › Licences offline.
func writeLicences(e CatalogueEntry, dir string) error {
	for _, l := range e.Licences {
		if l.Embedded == "" {
			continue // it comes with an archive
		}
		text, err := heldText(l)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(l.Text))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// embeddedText is the app's own copy of a licence's text, "" when it has
// none, or none of the bytes the catalogue names.
func embeddedText(l LicencePart) string {
	text, err := heldText(l)
	if err != nil {
		return ""
	}
	return string(text)
}

// heldText is the app's own copy of a licence's text, when it holds one
// whose SHA-256 is the catalogue's.
func heldText(l LicencePart) ([]byte, error) {
	if l.Embedded == "" {
		return nil, fmt.Errorf("the app holds no text of %s", l.SPDX)
	}
	text, err := licenceTexts.ReadFile(licencesFolderName + l.Embedded + ".txt")
	if err != nil {
		return nil, fmt.Errorf("the app holds no text of %s", l.Embedded)
	}
	if sum := sha256.Sum256(text); hex.EncodeToString(sum[:]) != l.SHA256 {
		return nil, fmt.Errorf("the app's text of %s is not the one the catalogue names", l.Embedded)
	}
	return text, nil
}
