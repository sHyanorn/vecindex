package ann

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Dataset is a file of docs/DECISIONS.md D013.
type Dataset struct {
	Name string
	URL  string
	Size int64
}

// Datasets are the benchmark's files, by name.
var Datasets = []Dataset{
	{"glove-100-angular", "https://ann-benchmarks.com/glove-100-angular.hdf5", 485413888},
	{"nytimes-256-angular", "https://ann-benchmarks.com/nytimes-256-angular.hdf5", 315208288},
	{"yandex-200-cosine", "https://huggingface.co/datasets/vector-index-bench/vibe/resolve/07b387891a221b7b073b83d2f752b76462e5fa03/yandex-200-cosine.hdf5", 2002416192},
	{"sift-128-euclidean", "https://ann-benchmarks.com/sift-128-euclidean.hdf5", 525128288}, // L2 (D029); ANN_SIFT1M, CC0
}

// ReadSums reads a sha256sum-style file: per line a hex SHA-256, two
// spaces and a file name.
func ReadSums(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		sum, name, ok := strings.Cut(sc.Text(), "  ")
		if !ok || len(sum) != 64 {
			return nil, fmt.Errorf("%s: bad line %q", path, sc.Text())
		}
		out[name] = sum
	}
	return out, sc.Err()
}

// Fetch downloads d into dir as <name>.hdf5 unless a file of its size is
// there, and checks its SHA-256 against want. With want empty it returns
// the SHA-256 it found, for a first download to record; the caller decides.
func Fetch(d Dataset, dir, want string) (string, error) {
	path := filepath.Join(dir, d.Name+".hdf5")
	if st, err := os.Stat(path); err != nil || st.Size() != d.Size {
		if err := download(d, path); err != nil {
			return "", err
		}
	}
	got, err := FileSHA256(path)
	if err != nil {
		return "", err
	}
	if want != "" && got != want {
		return got, fmt.Errorf("%s: SHA-256 %s, want %s", path, got, want)
	}
	return got, nil
}

func download(d Dataset, path string) error {
	resp, err := http.Get(d.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", d.URL, resp.Status)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("GET %s: %w", d.URL, err)
	}
	if n != d.Size {
		return fmt.Errorf("GET %s: %d bytes, want %d", d.URL, n, d.Size)
	}
	return os.Rename(tmp, path)
}
