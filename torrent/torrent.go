package torrent

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"github.com/BogdanR6/bittorrent/bencode"
)

// bencodeInfo represents the info dictionary from a torrent file's bencoded data.
// It contains metadata about the files in the torrent.
type bencodeInfo struct {
	Pieces      string `bencode:"pieces"`
	PieceLength int    `bencode:"piece length"`
	Length      int    `bencode:"length"`
	Name        string `bencode:"name"`
}

// hash computes the SHA-1 of the bencoded info dictionary.
// This hash is used as the unique id for the torrent.
func (i *bencodeInfo) hash() ([20]byte, error) {
	var buff bytes.Buffer
	err := bencode.Marshal(&buff, *i)
	if err != nil {
		return [20]byte{}, err
	}
	h := sha1.Sum(buff.Bytes())
	return h, nil
}

// splitPieceHashes splits the concatenated piece hashes into individual SHA-1 hashes.
// It returns an error if the pieces are not all complete.
func (i *bencodeInfo) splitPiceHashes() ([][20]byte, error) {
	hashLen := 20 // len of sha1 hash
	buff := []byte(i.Pieces)
	if len(buff)%hashLen != 0 {
		err := fmt.Errorf("Received malformed pieces of length %d", len(buff))
		return nil, err
	}

	numHashes := len(buff) / hashLen
	hashes := make([][20]byte, numHashes)

	for i := range numHashes {
		copy(hashes[i][:], buff[i*hashLen:(i+1)*hashLen])
	}
	return hashes, nil
}

// bencodeTorrent represents the raw bencoded structure of a .torrent file.
type bencodeTorrent struct {
	Announce string      `bencode:"announce"`
	Info     bencodeInfo `bencode:"info"`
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

// toTorrentFile converts a bencodeTorrent to a TorrentFile by computing
// the info hash and splitting piece hashes.
func (bto bencodeTorrent) toTorrentFile() (TorrentFile, error) {
	infoHash, err := bto.Info.hash()
	if err != nil {
		return TorrentFile{}, err
	}

	picesHashes, err := bto.Info.splitPiceHashes()
	if err != nil {
		return TorrentFile{}, err
	}

	t := TorrentFile{
		Announce:    bto.Announce,
		InfoHash:    infoHash,
		PieceHashes: picesHashes,
		PieceLength: bto.Info.Length,
		Length:      bto.Info.Length,
		Name:        bto.Info.Name,
	}
	return t, nil
}

// buildTrackerURL makes GET request to the 'announce' URL (from the .torent file)
func (t *TorrentFile) buildTrackerURL(peerID [20]byte, port uint16) (string, error) {
	baseUrl, err := url.Parse(t.Announce)
	if err != nil {
		return "", err
	}

	params := url.Values{
		"info_hash":  []string{string(t.InfoHash[:])},
		"peer_id":    []string{string(peerID[:])},
		"port":       []string{strconv.Itoa(int(port))},
		"uploaded":   []string{"0"},
		"downloaded": []string{"0"},
		"compact":    []string{"1"},
		"left":       []string{strconv.Itoa(t.Length)},
	}

	baseUrl.RawQuery = params.Encode()
	return baseUrl.String(), nil
}
