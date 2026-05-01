package ghupdate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseFindAssetBySuffix(t *testing.T) {
	r := release{
		Assets: []*releaseAsset{
			{Name: "test1.zip", Id: 1},
			{Name: "test2.zip", Id: 2},
			{Name: "test22.zip", Id: 22},
			{Name: "test3.zip", Id: 3},
		},
	}

	asset, err := r.findAssetBySuffix("2.zip")
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}

	if asset.Id != 2 {
		t.Fatalf("Expected asset with id %d, got %v", 2, asset)
	}
}

func TestVerifyDownloadChecksumPasses(t *testing.T) {
	content := []byte("hello")
	tmp := t.TempDir()
	assetPath := filepath.Join(tmp, "agent.tar.gz")
	if err := os.WriteFile(assetPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	// SHA256 of "hello": 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
	checksums := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  agent.tar.gz\n"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(checksums))
	}))
	defer srv.Close()

	if err := verifyDownloadChecksum(context.Background(), http.DefaultClient, srv.URL, assetPath, "agent.tar.gz"); err != nil {
		t.Fatalf("expected pass, got %v", err)
	}
}

func TestVerifyDownloadChecksumFails(t *testing.T) {
	content := []byte("tampered")
	tmp := t.TempDir()
	assetPath := filepath.Join(tmp, "agent.tar.gz")
	if err := os.WriteFile(assetPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	// SHA256 of "hello" — content is "tampered" so this should fail
	checksums := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  agent.tar.gz\n"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(checksums))
	}))
	defer srv.Close()

	if err := verifyDownloadChecksum(context.Background(), http.DefaultClient, srv.URL, assetPath, "agent.tar.gz"); err == nil {
		t.Fatal("expected mismatch error, got nil")
	}
}

func TestVerifyDownloadChecksumNoEntry(t *testing.T) {
	content := []byte("hello")
	tmp := t.TempDir()
	assetPath := filepath.Join(tmp, "unknown.tar.gz")
	if err := os.WriteFile(assetPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	// checksums.txt doesn't contain "unknown.tar.gz"
	checksums := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  other-file.tar.gz\n"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(checksums))
	}))
	defer srv.Close()

	if err := verifyDownloadChecksum(context.Background(), http.DefaultClient, srv.URL, assetPath, "unknown.tar.gz"); err == nil {
		t.Fatal("expected error for missing checksum entry, got nil")
	}
}

func TestVerifyDownloadChecksumStatusError(t *testing.T) {
	content := []byte("hello")
	tmp := t.TempDir()
	assetPath := filepath.Join(tmp, "agent.tar.gz")
	if err := os.WriteFile(assetPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	// Server returns 404
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	err := verifyDownloadChecksum(context.Background(), http.DefaultClient, srv.URL, assetPath, "agent.tar.gz")
	if err == nil {
		t.Fatal("expected error for 404 status, got nil")
	}
	if !strings.Contains(err.Error(), "(404)") {
		t.Fatalf("expected 404 in error message, got: %v", err)
	}
}

func TestExtractFailure(t *testing.T) {
	testDir := t.TempDir()

	// Test with missing zip file
	missingZipPath := filepath.Join(testDir, "missing_test.zip")
	extractedPath := filepath.Join(testDir, "zip_extract")

	if err := extract(missingZipPath, extractedPath); err == nil {
		t.Fatal("Expected Extract to fail due to missing zip file")
	}

	// Test with missing tar.gz file
	missingTarPath := filepath.Join(testDir, "missing_test.tar.gz")

	if err := extract(missingTarPath, extractedPath); err == nil {
		t.Fatal("Expected Extract to fail due to missing tar.gz file")
	}
}
