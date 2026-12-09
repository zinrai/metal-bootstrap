package main

import (
	"bytes"
	"testing"
)

// A directory extent whose first record claims a length of 10 bytes.
func directoryWithShortRecord() (*bytes.Reader, isoNode) {
	extent := make([]byte, isoSectorSize)
	extent[0] = 10
	return bytes.NewReader(extent), isoNode{lba: 0, size: isoSectorSize, isDir: true}
}

func TestShortDirectoryRecordIsAnError(t *testing.T) {
	image, dir := directoryWithShortRecord()

	_, _, err := isoChild(image, dir, "VMLINUZ")

	if err == nil {
		t.Error("a directory with a 10-byte record was read without an error")
	}
}
