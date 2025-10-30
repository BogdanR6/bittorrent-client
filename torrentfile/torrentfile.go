package torrentfile

import (
	"io"

	"github.com/BogdanR6/bittorrent/bencode"
)

// TorrentFile represents a parsed .torrent file with decoded metadata.
// This is the main structure used throughout the client after parsing.
type TorrentFile struct {
	Announce    string     // Tracker URL
	InfoHash    [20]byte   // SHA-1 hash of the info dictionary
	PieceHashes [][20]byte // SHA-1 hashes of each piece
	PieceLength int        // Length of each piece in bytes
	Length      int        // Total file length in bytes
	Name        string     // Suggested filename
}

// Open parses a torrent file from the provided reader.
// It returns an error if the bencoded data cannot be unmarshaled.
func Open(r io.Reader) (*bencodeTorrent, error) {
	bto := bencodeTorrent{}
	err := bencode.Unmarshal(r, &bto)
	if err != nil {
		return nil, err
	}
	return &bto, nil
}
