package modelmanager

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// The runtime pack (ADR 0047 §16): ONNX Runtime from NuGet, cuBLAS and
// cuDNN from NVIDIA, each an archive fetched onto the owner's machine after
// its licence is shown, the files the worker needs taken out, the archive
// abandoned as a part. Every file is checked before load_runtime.

// The reasons the model features are off (api.Features.Reason).
const (
	ReasonNoNVIDIA  = "no_nvidia"
	ReasonNoReading = "no_gpu_reading"
	ReasonDriverOld = "driver_old"
	ReasonCardOld   = "card_old"
	ReasonVCRuntime = "vc_runtime_missing"
	minDriver       = 580 // CUDA 13 needs R580 or newer
	minComputeMajor = 7   // and a card of compute capability 7.5 (Turing) or more
	minComputeMinor = 5
)

// Features says whether the model features can run here, and if not, why.
func (m *Manager) Features() api.Features {
	info, err := m.plat.GPUInfo()
	f := api.Features{Card: info.Name, Driver: info.Driver, VCMissing: append([]string{}, info.RuntimeMissing...)}
	switch {
	case err != nil:
		f.Reason = ReasonNoReading
	case !info.NVIDIA:
		f.Reason = ReasonNoNVIDIA
	case driverMajor(info.Driver) < minDriver:
		f.Reason = ReasonDriverOld
	case info.ComputeMajor < minComputeMajor || (info.ComputeMajor == minComputeMajor && info.ComputeMinor < minComputeMinor):
		f.Reason = ReasonCardOld
	case len(info.RuntimeMissing) > 0:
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
	return c.LoadRuntimeParams{Dir: models.PackDir(m.rootPath(ctx), e.Version)}, true
}

// readyPack is the GPU pack's row and entry, when one is ready.
func (m *Manager) readyPack(ctx context.Context) (c.InstalledModel, models.CatalogueEntry, bool) {
	return m.readyRuntime(ctx, c.RoleRuntime)
}

// readyRuntime is the row and entry of the runtime of the role, when one
// is ready.
func (m *Manager) readyRuntime(ctx context.Context, role c.ModelRole) (c.InstalledModel, models.CatalogueEntry, bool) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return c.InstalledModel{}, models.CatalogueEntry{}, false
	}
	for _, row := range rows {
		if row.Role == role && row.State == c.ModelReady {
			if _, e, err := m.installed(ctx, row.ID); err == nil {
				return row, e, true
			}
		}
	}
	return c.InstalledModel{}, models.CatalogueEntry{}, false
}

// VerifyPack checks every file of the pack in p.Dir against its entry
// before the worker loads it: one missing, or of another size, or one
// that changed since it was checked and now hashes differently, makes the
// pack failed ("Download again"), and load_runtime is not sent. The
// supervisor calls it (worker.Supervisor.SetPackCheck).
func (m *Manager) VerifyPack(ctx context.Context, p c.LoadRuntimeParams) error {
	m.packMu.Lock()
	defer m.packMu.Unlock()
	row, e, ok := m.readyPack(ctx)
	if !ok {
		return errors.New("no runtime pack is installed and ready")
	}
	bad, err := verifyPackFiles(e, p.Dir)
	if err != nil {
		m.setState(ctx, row.ID, c.ModelFailed, models.DetailPackFile+bad)
		return err
	}
	if built := m.workerOrt(); built != "" && e.OrtVersion != "" && !sameMinor(built, e.OrtVersion) {
		m.setState(ctx, row.ID, c.ModelFailed, models.DetailOrtVersion+built)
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
func verifyPackFiles(e models.CatalogueEntry, dir string) (string, error) {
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
func verifyOne(x models.Extract, dir string, rec recorded) (recorded, error) {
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
	sum, _, err := fetch.HashFile(path)
	if err != nil {
		return rec, err
	}
	if sum != x.SHA256 {
		return rec, &fetch.HashError{Name: x.To, Want: x.SHA256, Got: sum}
	}
	return now, nil
}

func readRecord(dir string) map[string]recorded {
	rec := map[string]recorded{}
	data, err := os.ReadFile(filepath.Join(dir, models.PackRecord))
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
	return os.WriteFile(filepath.Join(dir, models.PackRecord), data, 0o644)
}

// recordPack records the files just taken out and checked.
func recordPack(e models.CatalogueEntry, dir string) error {
	_, err := verifyPackFiles(e, dir)
	return err
}

// fetchArchive fetches an archive into its part, takes its files out and
// checks each, then abandons the part: the archive is not kept.
func fetchArchive(ctx context.Context, d *fetch.Fetcher, f models.File, dir string) error {
	if extracted(f, dir) {
		return nil
	}
	adir := filepath.Join(dir, models.ArchiveDir)
	if err := os.MkdirAll(adir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(adir, f.Name)
	p, err := d.FetchPart(ctx, fetchable(f), path)
	if err != nil {
		return err
	}
	if p == nil { // whole at its name: taken out and left, as it is not a part
		return extractFrom(ctx, path, f, dir)
	}
	if err := extractAll(ctx, p.File(), f, dir); err != nil {
		_ = p.Close()
		return err
	}
	p.Abandon()
	return nil
}

// fetchCopied fetches a runtime's plain file, a licence's text, into the
// folder its archives come into, where a file got by hand is put too, and
// copies it to its place in the runtime's folder.
func fetchCopied(ctx context.Context, d *fetch.Fetcher, f models.File, dir string) error {
	target := filepath.Join(dir, filepath.FromSlash(f.Name))
	if ok, err := fetch.Whole(fetchable(f), target); ok || err != nil {
		return err
	}
	got := filepath.Join(dir, models.ArchiveDir, filepath.FromSlash(f.Name))
	if err := os.MkdirAll(filepath.Dir(got), 0o755); err != nil {
		return err
	}
	if err := d.Fetch(ctx, fetchable(f), got); err != nil {
		return err
	}
	return copyThroughPart(ctx, got, models.File{Name: f.Name, Size: f.Size, SHA256: f.SHA256}, target, fetch.NewPart)
}

// newPart makes the part a file is written through: fetch.NewPart, or
// fetch.NewPartOver for one that replaces a file of the app's own.
type newPart func(path string) (*fetch.PartFile, error)

// copyThroughPart copies the file at from to target through its part,
// checked against f.
func copyThroughPart(ctx context.Context, from string, f models.File, target string, part newPart) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	return writeChecked(ctx, src, f, target, part)
}

// writeChecked writes what src holds to target through a part file, kept
// only when its size and SHA-256 are f's and it got its name: what src
// holds is on this computer, so it is written again.
func writeChecked(ctx context.Context, src io.Reader, f models.File, target string, part newPart) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	p, err := part(target)
	if err != nil {
		return err
	}
	sum, n, err := fetch.HashReader(io.TeeReader(src, p.File()))
	if err != nil {
		p.Abandon()
		return err
	}
	if n != f.Size || sum != f.SHA256 {
		p.Abandon()
		return &fetch.HashError{Name: f.Name, Want: f.SHA256, Got: sum}
	}
	if err := p.Finish(ctx); err != nil {
		p.Abandon()
		return err
	}
	return nil
}

func extractFrom(ctx context.Context, path string, f models.File, dir string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return extractAll(ctx, file, f, dir)
}

// extractAll takes the archive's files out into dir.
func extractAll(ctx context.Context, r io.ReaderAt, f models.File, dir string) error {
	zr, err := zip.NewReader(r, f.Size)
	if err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	rec := readRecord(dir)
	for _, x := range f.Extract {
		if err := extractOne(ctx, zr, x, dir, rec); err != nil {
			return err
		}
	}
	return nil
}

// placesFree is the fetch.HashError of a file in the way of one the entry's
// archives hold, found before anything is downloaded for it.
func placesFree(e models.CatalogueEntry, dir string) error {
	rec := readRecord(dir)
	for _, f := range e.Files {
		for _, x := range f.Extract {
			if _, _, err := atPlace(x, dir, rec); err != nil {
				return err
			}
		}
	}
	return nil
}

// atPlace looks at the place of a file out of an archive: whole when the
// file is there already, else the part to write it through. One that
// changed since the record rec had it right is the app's own, written over
// ("Download again"); one the record does not know is in the way, a
// fetch.HashError, and is not touched.
func atPlace(x models.Extract, dir string, rec map[string]recorded) (whole bool, part newPart, err error) {
	if _, err := verifyOne(x, dir, rec[x.To]); err == nil {
		return true, nil, nil
	}
	if _, own := rec[x.To]; own {
		return false, fetch.NewPartOver, nil
	}
	whole, err = fetch.Whole(fetchable(extracting(x)), filepath.Join(dir, filepath.FromSlash(x.To)))
	return whole, fetch.NewPart, err
}

// extracting is a file out of an archive as a file of its own.
func extracting(x models.Extract) models.File {
	return models.File{Name: x.To, Size: x.Size, SHA256: x.SHA256}
}

// extractOne writes one file through its part and checks it.
func extractOne(ctx context.Context, zr *zip.Reader, x models.Extract, dir string, rec map[string]recorded) error {
	whole, part, err := atPlace(x, dir, rec)
	if whole || err != nil {
		return err
	}
	zf, err := zr.Open(x.From)
	if err != nil {
		return fmt.Errorf("%s: %w", x.From, err)
	}
	defer zf.Close()
	return writeChecked(ctx, zf, extracting(x), filepath.Join(dir, filepath.FromSlash(x.To)), part)
}

// extracted says whether every file of the archive is in dir and right:
// hashed again unless the record has it as it is. Each file found right is
// recorded at once, so the checks of room and the retries of a download
// that stops part way hash it only once.
func extracted(f models.File, dir string) bool {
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
			logger.Error("writing the pack's record", "err", err)
		}
	}
	return ok
}

func extractSize(f models.File) int64 {
	var n int64
	for _, x := range f.Extract {
		n += x.Size
	}
	return n
}

// writeLicences writes the licence texts the app holds itself (Apache-2.0)
// into the model's folder, for About › Licences offline.
func writeLicences(e models.CatalogueEntry, dir string) error {
	for _, l := range e.Licences {
		if !e.Writes(l) {
			continue // it comes with an archive
		}
		text, err := models.HeldText(l)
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
