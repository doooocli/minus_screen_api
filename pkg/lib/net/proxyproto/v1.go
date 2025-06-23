package proxyproto

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
)

var bCRLF = []byte("\r\n")

// readHeader assumes the passed buf contains the first 13 bytes which should look like one of
// the following. (Where XX is the start of the tcp address)
//
//	"PROXY TCP4 XX"
//	"PROXY TCP6 XX"
//	"PROXY UNKNOWN"
func v1ReadHeader(buf []byte, r io.Reader) (*Header, error) {
	// For "UNKNOWN", the rest of the line before the CRLF may be omitted by the
	// sender, and the receiver must ignore anything presented before the CRLF is found.
	if bytes.Equal(buf[6:13], []byte("UNKNOWN")) {
		b, err := readUntilCRLF(buf, r, 13)
		if err != nil {
			return nil, fmt.Errorf("while looking for CRLF after UNKNOWN proto: %w", err)
		}
		return &Header{IsLocal: true, Version: 1, Unknown: b}, nil
	}

	var idx int
	if bytes.Equal(buf[6:10], []byte("TCP4")) {
		// Minimum TCP4 line is `PROXY TCP4 1.1.1.1 1.1.1.1 2 3\r\n` which is 32 bytes, minus the 13 we have
		// already read which leaves 18, so we optimistically read them now.
		if _, err := io.ReadFull(r, buf[13:32]); err != nil {
			return nil, fmt.Errorf("while reading tcp4 addresses: %w", err)
		}

		// If the optimistic read ended in CRLF then no more bytes to read
		if bytes.Equal(buf[30:32], bCRLF) {
			return v1ParseHeader(buf[0:30])
		}
		idx = 32
	}

	if bytes.Equal(buf[6:10], []byte("TCP6")) {
		// Minimum TCP6 line is `PROXY TCP6 ::1 ::1 2 3\r\n` which is 24 bytes, minus the 13 we have
		// already read which leaves 11, so we optimistically read them now.
		if _, err := io.ReadFull(r, buf[13:24]); err != nil {
			return nil, fmt.Errorf("while reading tcp6 addresses: %w", err)
		}

		//fmt.Printf("CRLF: %X\n", buf[22:24])
		// If the optimistic read ended in CRLF then no more bytes to read
		if bytes.Equal(buf[22:24], bCRLF) {
			return v1ParseHeader(buf[0:22])
		}
		idx = 24
	}

	if idx == 0 {
		return nil, fmt.Errorf("unrecognized protocol '%s'", buf[6:10])
	}

	// else we have more bytes to read until we find the CRLF
	b, err := readUntilCRLF(buf, r, idx)
	if err != nil {
		return nil, fmt.Errorf("while looking for CRLF after proto: %w", err)
	}
	return v1ParseHeader(b)
}

// readUntilCRLF reads from the reader placing the bytes into `buf` starting at `idx` until
// it finds the terminating CRLF or we exceed 107 bytes which is the max length of the v1
// proxy proto header.
func readUntilCRLF(buf []byte, r io.Reader, idx int) ([]byte, error) {
	// Read until we find the CRLF or we hit our max possible header length
	for idx < len(buf) {
		c, err := r.Read(buf[idx : idx+1])
		if c != 1 {
			return nil, errors.New("expected to read more bytes, but got none")
		}
		if err != nil {
			return nil, err
		}
		if bytes.Equal(buf[idx-1:idx+1], bCRLF) {
			return buf[0 : idx-1], nil
		}
		idx++
	}
	return nil, errors.New("gave up after 107 bytes")
}

// parseHeader parses the provided v1 proxy protocol header in the form
// "PROXY TCP4 1.1.1.1 1.1.1.1 2 3" into it's individual parts
func v1ParseHeader(buf []byte) (*Header, error) {
	bs := bytes.Fields(buf[11:])
	if len(bs) < 4 {
		return nil, errors.New("not enough fields in v1 header")
	}
	srcIP := net.ParseIP(string(bs[0]))
	if srcIP == nil {
		return nil, fmt.Errorf("invalid src ip '%s'", string(bs[0]))
	}
	dstIP := net.ParseIP(string(bs[1]))
	if dstIP == nil {
		return nil, fmt.Errorf("invalid dst ip '%s'", string(bs[1]))
	}
	srcPort, err := strconv.Atoi(string(bs[2]))
	if err != nil {
		return nil, fmt.Errorf("invalid src port '%s'", string(bs[2]))
	}
	dstPort, err := strconv.Atoi(string(bs[3]))
	if err != nil {
		return nil, fmt.Errorf("invalid dst port '%s'", string(bs[3]))
	}
	return &Header{
		Version: 1,
		SrcAddr: &net.TCPAddr{IP: srcIP, Port: srcPort},
		DstAddr: &net.TCPAddr{IP: dstIP, Port: dstPort},
	}, nil
}

func (h *Header) v1EncodeHeader() ([]byte, error) {
	if len(h.Unknown) > 0 {
		return slices.Concat([]byte("PROXY UNKNOWN "), h.Unknown, []byte("\r\n")), nil
	}
	if h.SrcAddr == nil {
		return nil, errors.New("missing src address")
	}
	if h.DstAddr == nil {
		return nil, errors.New("missing dst address")
	}
	srcAddr, ok := h.SrcAddr.(*net.TCPAddr)
	if !ok {
		return nil, errors.New("invalid src address")
	}
	dstAddr, ok := h.DstAddr.(*net.TCPAddr)
	if !ok {
		return nil, errors.New("invalid dst address")
	}
	if len(srcAddr.IP) != len(dstAddr.IP) {
		return nil, errors.New("src and dst address have different length")
	}
	tcpv := "TCP4"
	if srcAddr.IP.To4() == nil {
		tcpv = "TCP6"
	}
	return []byte(fmt.Sprintf("PROXY %s %s %s %d %d\r\n", tcpv, srcAddr.IP.String(), dstAddr.IP.String(), srcAddr.Port, dstAddr.Port)), nil
}
