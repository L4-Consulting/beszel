package ghupdate

import (
	"os"
	"path/filepath"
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

func TestReleaseFindAssetBySuffixChecksums(t *testing.T) {
	r := release{
		Assets: []*releaseAsset{
			{Name: "beszel_0.18.7_linux_amd64.tar.gz", Id: 1},
			{Name: "beszel_0.18.7_checksums.txt", Id: 2},
			{Name: "beszel-agent_0.18.7_linux_amd64.tar.gz", Id: 3},
		},
	}

	asset, err := r.findAssetBySuffix("checksums.txt")
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}

	if asset.Id != 2 {
		t.Fatalf("Expected asset with id %d, got %v", 2, asset)
	}
}

func TestVerifySHA256Checksum_Success(t *testing.T) {
	dir := t.TempDir()

	// Create a test file with known content
	testContent := []byte("test data for checksum")
	testFilePath := filepath.Join(dir, "testfile.bin")
	if err := os.WriteFile(testFilePath, testContent, 0644); err != nil {
		t.Fatal(err)
	}

	// Compute the SHA256 of the test content
	expectedHash := "916f0027a575074ce72a331777c3478d6513f786a591bd892da1a577bf2335f9"

	// Create checksums file
	checksumsContent := expectedHash + "  testfile.bin\n" + "aaaa  otherfile.bin\n"
	checksumsPath := filepath.Join(dir, "checksums.txt")
	if err := os.WriteFile(checksumsPath, []byte(checksumsContent), 0644); err != nil {
		t.Fatal(err)
	}

	if err := verifySHA256Checksum(testFilePath, "testfile.bin", checksumsPath); err != nil {
		t.Fatalf("Expected success, got err: %v", err)
	}
}

func TestVerifySHA256Checksum_Mismatch(t *testing.T) {
	dir := t.TempDir()

	// Create a test file
	testContent := []byte("test data for checksum")
	testFilePath := filepath.Join(dir, "testfile.bin")
	if err := os.WriteFile(testFilePath, testContent, 0644); err != nil {
		t.Fatal(err)
	}

	// Use wrong hash
	checksumsContent := "0000000000000000000000000000000000000000000000000000000000000000  testfile.bin\n"
	checksumsPath := filepath.Join(dir, "checksums.txt")
	if err := os.WriteFile(checksumsPath, []byte(checksumsContent), 0644); err != nil {
		t.Fatal(err)
	}

	if err := verifySHA256Checksum(testFilePath, "testfile.bin", checksumsPath); err == nil {
		t.Fatal("Expected error for hash mismatch, got nil")
	}
}

func TestVerifySHA256Checksum_MissingEntry(t *testing.T) {
	dir := t.TempDir()

	testContent := []byte("test data")
	testFilePath := filepath.Join(dir, "testfile.bin")
	if err := os.WriteFile(testFilePath, testContent, 0644); err != nil {
		t.Fatal(err)
	}

	// Checksums file that doesn't mention testfile.bin
	checksumsContent := "aaaa  otherfile.bin\n"
	checksumsPath := filepath.Join(dir, "checksums.txt")
	if err := os.WriteFile(checksumsPath, []byte(checksumsContent), 0644); err != nil {
		t.Fatal(err)
	}

	if err := verifySHA256Checksum(testFilePath, "testfile.bin", checksumsPath); err == nil {
		t.Fatal("Expected error for missing entry, got nil")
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
