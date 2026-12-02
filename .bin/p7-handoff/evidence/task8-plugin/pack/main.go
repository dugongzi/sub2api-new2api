// Build a signed, single-runtime fixture. The one-use private key stays in memory.
package main

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func build(binary, arch, dir string) error {
	data, err := os.ReadFile(binary)
	if err != nil {
		return err
	}
	key := "linux-" + arch
	path := "runtimes/" + key + "/plugin"
	files := map[string][]byte{path: data, "ui/index.html": []byte("<!doctype html><title>Task 8 marker</title>")}
	hashes := map[string]string{}
	for name, b := range files {
		sum := sha256.Sum256(b)
		hashes[name] = hex.EncodeToString(sum[:])
	}
	m := map[string]any{"schema_version": 1, "id": "local.task8.marker", "name": "Task 8 marker", "version": "1.0.0", "requires": map[string]any{"sub2api": ">=0.0.0-0", "plugin_protocol": 1, "transport_api": 1, "ui_bridge": 1}, "capabilities": []any{map[string]string{"id": "openai.oauth.outbound_transport.v1", "platform": "openai", "account_type": "oauth"}}, "runtimes": map[string]any{key: map[string]string{"path": path}}, "ui": map[string]string{"entrypoint": "ui/index.html"}, "files": hashes}
	manifest, err := json.Marshal(m)
	if err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	sig, err := json.Marshal(map[string]string{"algorithm": "ed25519", "key_id": "task8-local", "signature": base64.StdEncoding.EncodeToString(ed25519.Sign(priv, manifest))})
	if err != nil {
		return err
	}
	files["manifest.json"] = manifest
	files["signature.json"] = sig
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	archive, err := os.Create(filepath.Join(dir, "marker.s2plugin"))
	if err != nil {
		return err
	}
	defer archive.Close()
	z := zip.NewWriter(archive)
	for _, name := range []string{"manifest.json", "signature.json", path, "ui/index.html"} {
		entry, err := z.Create(name)
		if err != nil {
			return err
		}
		if _, err = entry.Write(files[name]); err != nil {
			return err
		}
	}
	if err = z.Close(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "publisher.pub"), []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0644)
}
func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: pack binary GOARCH output-dir")
	}
	if err := build(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		log.Fatal(fmt.Errorf("package fixture: %w", err))
	}
}
