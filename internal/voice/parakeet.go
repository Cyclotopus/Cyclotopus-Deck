package voice

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

const parakeetModelURL = "https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8.tar.bz2"

// Status describes the local Parakeet Ultra model state.
type Status struct {
	Downloaded  bool   `json:"downloaded"`
	Downloading bool   `json:"downloading"`
	Progress    int    `json:"progress"`
	ModelDir    string `json:"model_dir"`
	Error       string `json:"error,omitempty"`
}

// Manager handles downloading and running the offline Parakeet Ultra model.
type Manager struct {
	mu          sync.RWMutex
	modelDir    string
	downloading bool
	progress    int
	lastErr     string
}

// NewManager creates a voice Manager storing models under ~/.agent-room/models/parakeet-ultra.
func NewManager() *Manager {
	home, _ := os.UserHomeDir()
	return &Manager{
		modelDir: filepath.Join(home, ".agent-room", "models", "parakeet-ultra"),
	}
}

// GetStatus returns the current download/availability status of Parakeet Ultra.
func (m *Manager) GetStatus() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, err := os.Stat(filepath.Join(m.modelDir, "tokens.txt"))
	return Status{
		Downloaded:  err == nil,
		Downloading: m.downloading,
		Progress:    m.progress,
		ModelDir:    m.modelDir,
		Error:       m.lastErr,
	}
}

// StartDownload downloads and extracts the Parakeet Ultra model in the background.
func (m *Manager) StartDownload() error {
	m.mu.Lock()
	if m.downloading {
		m.mu.Unlock()
		return fmt.Errorf("download already in progress")
	}
	m.downloading = true
	m.progress = 0
	m.lastErr = ""
	m.mu.Unlock()

	go m.downloadLoop()
	return nil
}

func (m *Manager) downloadLoop() {
	defer func() {
		m.mu.Lock()
		m.downloading = false
		m.mu.Unlock()
	}()

	if err := os.MkdirAll(m.modelDir, 0o755); err != nil {
		m.setErr(err.Error())
		return
	}

	archivePath := filepath.Join(m.modelDir, "parakeet.tar.bz2")
	partPath := archivePath + ".part"

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = m.downloadWithResume(partPath)
		if err == nil {
			break
		}
	}
	if err != nil {
		m.setErr(err.Error())
		return
	}
	if err := os.Rename(partPath, archivePath); err != nil {
		m.setErr(err.Error())
		return
	}

	// Extract tar.bz2 stripping top-level directory
	cmd := exec.Command("tar", "-xjf", archivePath, "-C", m.modelDir, "--strip-components=1")
	if outBytes, err := cmd.CombinedOutput(); err != nil {
		m.setErr(fmt.Sprintf("extract failed: %v (%s)", err, strings.TrimSpace(string(outBytes))))
		return
	}
	_ = os.Remove(archivePath)

	m.mu.Lock()
	m.progress = 100
	m.mu.Unlock()
}

func (m *Manager) downloadWithResume(partPath string) error {
	var existing int64
	if st, err := os.Stat(partPath); err == nil {
		existing = st.Size()
	}

	req, err := http.NewRequest(http.MethodGet, parakeetModelURL, nil)
	if err != nil {
		return err
	}
	if existing > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", existing))
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}

	flags := os.O_CREATE | os.O_WRONLY
	if resp.StatusCode == http.StatusPartialContent {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
		existing = 0
	}

	out, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	total := existing + resp.ContentLength
	written := existing
	buf := make([]byte, 64*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if total > 0 && resp.ContentLength > 0 {
				m.mu.Lock()
				m.progress = int((written * 100) / total)
				m.mu.Unlock()
			}
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

func (m *Manager) setErr(msg string) {
	m.mu.Lock()
	m.lastErr = msg
	m.mu.Unlock()
}

// RemoveModel deletes the downloaded Parakeet Ultra model directory.
func (m *Manager) RemoveModel() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.downloading {
		return fmt.Errorf("download in progress")
	}
	m.progress = 0
	m.lastErr = ""
	return os.RemoveAll(m.modelDir)
}

// TranscribeWAV runs offline transcription on a 16kHz mono WAV file using sherpa-onnx-offline if available.
func (m *Manager) TranscribeWAV(wavPath string) (string, error) {
	st := m.GetStatus()
	if !st.Downloaded {
		return "", fmt.Errorf("modelo Parakeet Ultra não baixado")
	}

	home, _ := os.UserHomeDir()
	bundledBin := filepath.Join(home, ".agent-room", "bin", "sherpa-onnx-offline")
	bin := ""
	if _, err := os.Stat(bundledBin); err == nil {
		bin = bundledBin
	} else if p, err := exec.LookPath("sherpa-onnx-offline"); err == nil {
		bin = p
	}

	if bin != "" {
		cmd := exec.Command(
			bin,
			"--tokens="+filepath.Join(m.modelDir, "tokens.txt"),
			"--encoder="+filepath.Join(m.modelDir, "encoder.int8.onnx"),
			"--decoder="+filepath.Join(m.modelDir, "decoder.int8.onnx"),
			"--joiner="+filepath.Join(m.modelDir, "joiner.int8.onnx"),
			wavPath,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("transcribe: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return strings.TrimSpace(string(out)), nil
	}

	// Fallback to pipx sherpa_onnx python runtime if installed
	pyBin := filepath.Join(home, ".local", "pipx", "venvs", "sherpa-onnx", "bin", "python")
	if _, err := os.Stat(pyBin); err != nil {
		return "", fmt.Errorf("motor de voz offline não disponível neste ambiente")
	}

	pyScript := `
import sys, wave, struct, sherpa_onnx
model_dir, wav_path = sys.argv[1], sys.argv[2]
rec = sherpa_onnx.OfflineRecognizer.from_transducer(
    tokens=f"{model_dir}/tokens.txt",
    encoder=f"{model_dir}/encoder.int8.onnx",
    decoder=f"{model_dir}/decoder.int8.onnx",
    joiner=f"{model_dir}/joiner.int8.onnx",
    model_type="nemo_transducer",
)
with wave.open(wav_path, "rb") as w:
    sr = w.getframerate()
    frames = w.readframes(w.getnframes())
    samples = [s / 32768.0 for s in struct.unpack(f"<{len(frames)//2}h", frames)]
stream = rec.create_stream()
stream.accept_waveform(sr, samples)
rec.decode_stream(stream)
print(stream.result.text.strip())
`
	cmd := exec.Command(pyBin, "-c", pyScript, m.modelDir, wavPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("transcribe: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
