package torrentfile

import (
	"bytes"
	"crypto/sha1"
	"fmt"

	"github.com/BogdanR6/bittorrent/bencode"
)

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
