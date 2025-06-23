package proxyproto

import (
	"bytes"
	"fmt"
	"io"
	"net"
)

type Header struct {
	// Source is the ip address of the party that initiated the connection
	SrcAddr net.Addr
	// Destination is the ip address the remote party connected to; aka the address
	// the proxy was listening for connections on.
	DstAddr net.Addr
	// True if the proxy header was UNKNOWN (v1) or if proto was set to LOCAL (v2)
	// In which case Header.Source and Header.Destination will both be nil. TLVs still
	// maybe available if v2, and Header.Unknown will be populated if v1.
	IsLocal bool
	// The version of the proxy protocol parsed
	Version int
	// The unparsed TLVs (Type-Length-Value) that were appended to the end of
	// the v2 proto proxy header.
	RawTLVs []byte
	// Contains the complete header minus the CRLF if the proto was UNKNOWN
	Unknown []byte
}

var (
	V1Identifier = []byte("PROXY ")
	V2Identifier = []byte("\r\n\r\n\x00\r\nQUIT\n")
)

func ReadHeader(r io.Reader) (*Header, error) {
	var buf [108]byte

	// Read the first 13 bytes which should contain the identifier
	if _, err := io.ReadFull(r, buf[0:13]); err != nil {
		return nil, fmt.Errorf("while reading proxy proto identifier: %w", err)
	}

	// Look for V1 or V2 identifiers
	if bytes.HasPrefix(buf[0:13], V2Identifier) {
		h, err := v2ReadHeader(buf[0:], r)
		if err != nil {
			return nil, fmt.Errorf("while parsing proxy proto v2 header: %w", err)
		}
		return h, nil
	}

	if bytes.HasPrefix(buf[0:13], V1Identifier) {
		h, err := v1ReadHeader(buf[0:], r)
		if err != nil {
			return nil, fmt.Errorf("while parsing proxy proto v1 header: %w", err)
		}
		return h, nil
	}

	return nil, fmt.Errorf("expected proxy protocol; found v instead", buf[0:13])
}

func (h *Header) WriteTo(w io.Writer) error {
	var b []byte
	var err error
	switch h.Version {
	case 1:
		b, err = h.v1EncodeHeader()
	case 2:
		b, err = h.v2EncodeHeader()
	default:
		return fmt.Errorf("unsupported proxy proto version %d", h.Version)
	}
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}
