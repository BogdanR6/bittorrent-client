package torrent

import (
	"bytes"
	"crypto/sha1"
	"testing"
)

func TestBencodeInfoHash(t *testing.T) {
	tests := []struct {
		name string
		info bencodeInfo
		want [20]byte
	}{
		{
			name: "simple info",
			info: bencodeInfo{
				Pieces:      "xxxxxxxxxxxxxxxxxxxx", // 20 bytes
				PieceLength: 262144,
				Length:      999,
				Name:        "test.txt",
			},
			want: sha1.Sum([]byte("d6:lengthi999e4:name8:test.txt12:piece lengthi262144e6:pieces20:xxxxxxxxxxxxxxxxxxxxe")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.info.hash()
			if err != nil {
				t.Fatalf("hash() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("hash() = %x, want %x", got, tt.want)
			}
		})
	}
}

func TestSplitPieceHashes(t *testing.T) {
	tests := []struct {
		name    string
		pieces  string
		want    int // number of hashes
		wantErr bool
	}{
		{
			name:    "valid single hash",
			pieces:  "12345678901234567890",
			want:    1,
			wantErr: false,
		},
		{
			name:    "valid multiple hashes",
			pieces:  "1234567890123456789012345678901234567890",
			want:    2,
			wantErr: false,
		},
		{
			name:    "invalid length",
			pieces:  "123456789",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := bencodeInfo{Pieces: tt.pieces}
			got, err := info.splitPiceHashes()

			if tt.wantErr {
				if err == nil {
					t.Error("splitPieceHashes() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("splitPieceHashes() unexpected error = %v", err)
			}

			if len(got) != tt.want {
				t.Errorf("splitPieceHashes() got %d hashes, want %d", len(got), tt.want)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	// You'll need a sample .torrent file or create valid bencode
	validTorrent := []byte("d8:announce9:localhost4:infod6:lengthi999e4:name4:test12:piece lengthi262144e6:pieces20:xxxxxxxxxxxxxxxxxxxxee")

	r := bytes.NewReader(validTorrent)
	bt, err := Open(r)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	if bt.Announce != "localhost" {
		t.Errorf("Open() Announce = %v, want localhost", bt.Announce)
	}
}
