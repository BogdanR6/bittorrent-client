package torrentfile

import (
	"crypto/rand"
	"os"

	"github.com/BogdanR6/bittorrent/bencode"
	"github.com/BogdanR6/bittorrent/p2p"
)

// Port to listen on
const Port uint16 = 6881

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

// DownloadToFile downloads a torrent and writes it to a file
func (t *TorrentFile) DownloadToFile(path string) error {
	var peerID [20]byte
	_, err := rand.Read(peerID[:])
	if err != nil {
		return err
	}

	peers, err := t.requestPeers(peerID, Port)
	if err != nil {
		return err
	}

	torrent := p2p.Torrent{
		Peers:       peers,
		PeerID:      peerID,
		InfoHash:    t.InfoHash,
		PieceHashes: t.PieceHashes,
		PieceLength: t.PieceLength,
		Length:      t.Length,
		Name:        t.Name,
	}

	buf, err := torrent.Download()
	if err != nil {
		return err
	}

	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()
	_, err = outFile.Write(buf)
	if err != nil {
		return err
	}
	return nil
}

// Open parses a torrent file
func Open(path string) (TorrentFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return TorrentFile{}, err
	}
	defer file.Close()

	bto := bencodeTorrent{}
	err = bencode.Unmarshal(file, &bto)
	if err != nil {
		return TorrentFile{}, err
	}
	return bto.toTorrentFile()
}
