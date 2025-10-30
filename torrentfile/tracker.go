package torrentfile

import (
	"fmt"
	"net/url"
	"strconv"
)

// buildTrackerURL makes GET request to the 'announce' URL (from the .torent file)
func (t *TorrentFile) buildTrackerURL(peerID [20]byte, port uint16) (string, error) {
	baseURL, err := url.Parse(t.Announce)
	if err != nil {
		return "", err
	}

	params := url.Values{
		"peer_id":    []string{string(peerID[:])},
		"port":       []string{strconv.Itoa(int(port))},
		"uploaded":   []string{"0"},
		"downloaded": []string{"0"},
		"compact":    []string{"1"},
		"left":       []string{strconv.Itoa(t.Length)},
	}

	// Manually encode info_hash
	infoHashEscaped := ""
	for _, b := range t.InfoHash {
		infoHashEscaped += fmt.Sprintf("%%%02x", b)
	}
	params.Set("info_hash", infoHashEscaped)

	baseURL.RawQuery = params.Encode()
	return baseURL.String(), nil
}
