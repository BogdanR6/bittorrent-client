package peers

import (
	"encoding/binary"
	"fmt"
	"net"
	"strconv"
)

// Peers encodes connection information for a peer
type Peers struct {
	IP   net.IP
	Port uint16
}

// The 'peers' binary blob contains the IP addresses of each peer.
// It is composed out of 6 bytes groups like so:
// -> 4 bytes: the peer's IP address
// -> 2 bytes: the port in Big Endian representation
// Unmarshal parses peer IP addresses and ports from a buffer.
func Unmarshal(peersInfoBlobs []byte) ([]Peers, error) {
	const infoBlobSize = 6 // 4 for IP, 2 for port
	if len(peersInfoBlobs)%infoBlobSize != 0 {
		err := fmt.Errorf("Received malformed peers")
		return nil, err
	}
	infoBlobsCount := len(peersInfoBlobs) / infoBlobSize
	peersInfos := make([]Peers, infoBlobsCount)
	for i := range infoBlobsCount {
		offset := i * infoBlobSize

		// take the first 4 bytes for the IP
		peersInfos[i].IP = net.IP(peersInfoBlobs[offset : offset+4])
		// theke the last 2 bytes for Port
		peersInfos[i].Port = binary.BigEndian.Uint16(peersInfoBlobs[offset+4 : offset+6])
	}
	return peersInfos, nil
}

func (p Peers) String() string {
	return net.JoinHostPort(p.IP.String(), strconv.Itoa(int(p.Port)))
}
