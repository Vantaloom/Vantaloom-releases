// Repack a portable seed from a release as its npm package. The release already lists the package's SHA-256 (installers
// check downloads against it), so the output has to match byte for byte: file order, metadata and the Go toolchain count.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type file struct {
	path []string
	mode int64
	data []byte
}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: npm-seed <vantaloom-seed-os-arch.zip|tar.gz> <version> <output directory>")
	}
	seed, version, out := os.Args[1], os.Args[2], os.Args[3]

	target := strings.TrimPrefix(filepath.Base(seed), "vantaloom-seed-")
	target = strings.TrimSuffix(strings.TrimSuffix(target, ".zip"), ".tar.gz")
	system, arch, ok := strings.Cut(target, "-")
	if !ok {
		log.Fatalf("unexpected seed name %s", seed)
	}
	system = strings.Replace(system, "windows", "win32", 1)
	arch = strings.Replace(arch, "amd64", "x64", 1)
	name := "seed-" + system + "-" + arch

	files, err := read(seed)
	check(err)
	manifest, err := json.MarshalIndent(struct {
		Name    string   `json:"name"`
		Version string   `json:"version"`
		OS      []string `json:"os"`
		CPU     []string `json:"cpu"`
	}{"@vantaloom/" + name, version, []string{system}, []string{arch}}, "", "  ")
	check(err)
	files = append(files, file{[]string{"package.json"}, 0o644, manifest})
	slices.SortFunc(files, func(a, b file) int { return slices.Compare(a.path, b.path) })

	dst, err := os.Create(filepath.Join(out, name+"-"+version+".tgz"))
	check(err)
	gz := gzip.NewWriter(dst)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		check(tw.WriteHeader(&tar.Header{
			Name: "package/" + strings.Join(f.path, "/"), Mode: f.mode, Size: int64(len(f.data)),
			ModTime: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), Typeflag: tar.TypeReg,
		}))
		_, err := tw.Write(f.data)
		check(err)
	}
	check(tw.Close())
	check(gz.Close())
	check(dst.Close())
}

func read(seed string) (files []file, err error) {
	if strings.HasSuffix(seed, ".zip") {
		zr, err := zip.OpenReader(seed)
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		for _, entry := range zr.File {
			r, err := entry.Open()
			if err != nil {
				return nil, err
			}
			data, err := io.ReadAll(r)
			if err != nil {
				return nil, err
			}
			files = append(files, file{strings.Split(entry.Name, "/"), int64(entry.Mode().Perm()), data})
		}
		return files, nil
	}
	src, err := os.Open(seed)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	gz, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	for tr := tar.NewReader(gz); ; {
		header, err := tr.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files = append(files, file{strings.Split(header.Name, "/"), header.Mode, data})
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
