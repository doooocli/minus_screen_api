package proxyproto

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
)

const (
	ipv4AddressLen = 12
	ipv6AddressLen = 36
)

// readHeader assumes the passed buf contains the first 13 bytes which should look like
// the following. (Where X is the proto proxy version and command)
//
//	"\r\n\r\n\x00\r\nQUIT\nX"
func v2ReadHeader(buf []byte, r io.Reader) (*Header, error) {
	// Read the next 3 bytes which contain the proto, family and the length of the trailing header
	if _, err := io.ReadFull(r, buf[13:16]); err != nil {
		return nil, fmt.Errorf("while reading proto, family and length bytes: %w", err)
	}

	// Ensure the version is 2
	if (buf[12] & 0xF0) != 0x20 {
		return nil, fmt.Errorf("unexpected version number '%X' at pos '13'", buf[12]&0xF0)
	}

	// The length of the remainder of the header including any TLVs in network byte order
	length := binary.BigEndian.Uint16(buf[14:16])

	h := &Header{Version: 2}
	if buf[12]&0x0F == 0x00 { // LOCAL command
		h.IsLocal = true
		if length == 0 {
			return h, nil
		}
	}
	// 0x01 // PROXY command
	if length == 0 {
		return nil, errors.New("expected address but got zero length header")
	}
	switch buf[13] { //transport protocol & address family
	case 0x11, 0x12: // IPV4 (TCP/UDP)
		if _, err := io.ReadFull(r, buf[16:16+ipv4AddressLen]); err != nil {
			return nil, fmt.Errorf("while reading IPV4 address: %w", err)
		}
		length -= ipv4AddressLen
		tr := buf[16 : 16+ipv4AddressLen]

		srcIP := net.IPv4(tr[0], tr[1], tr[2], tr[3])
		dstIP := net.IPv4(tr[4], tr[5], tr[6], tr[7])
		srcPort := int(binary.BigEndian.Uint16(tr[8:10]))
		dstPort := int(binary.BigEndian.Uint16(tr[10:12]))

		if (buf[13] & 0x0F) == 0x02 { // UDP
			h.SrcAddr = &net.UDPAddr{IP: srcIP, Port: srcPort}
			h.DstAddr = &net.UDPAddr{IP: dstIP, Port: dstPort}
		} else { // TCP
			h.SrcAddr = &net.TCPAddr{IP: srcIP, Port: srcPort}
			h.DstAddr = &net.TCPAddr{IP: dstIP, Port: dstPort}
		}

	case 0x21, 0x22: // IPV6 (TCP/UDP)
		if _, err := io.ReadFull(r, buf[16:16+ipv6AddressLen]); err != nil {
			return nil, fmt.Errorf("while reading IPV6 address: %w", err)
		}
		length -= ipv6AddressLen
		tr := buf[16 : 16+ipv6AddressLen]

		srcIP := tr[0:16]
		dstIP := tr[16:32]
		srcPort := int(binary.BigEndian.Uint16(tr[32:34]))
		dstPort := int(binary.BigEndian.Uint16(tr[34:36]))
		if (buf[13] & 0x0F) == 0x02 { // UDP
			h.SrcAddr = &net.UDPAddr{IP: srcIP, Port: srcPort}
			h.DstAddr = &net.UDPAddr{IP: dstIP, Port: dstPort}
		} else { // TCP
			h.SrcAddr = &net.TCPAddr{IP: srcIP, Port: srcPort}
			h.DstAddr = &net.TCPAddr{IP: dstIP, Port: dstPort}
		}

	case 0x31, 0x32: // UNIX (STREAM/DGRAM)
		// Not implemented by haproxy and I see no need to implement it here, patches welcome!
		return nil, errors.New("received UNIX socket proxy command, currently not supported")

	default:
		return nil, fmt.Errorf("unexpected transport protocol & address family '%X'", buf[13])
	}

	// The HA proxy implementation does not limit the length of the proxy protocol header plus TLVs as
	// the proxy protocol is supposed to be used between trusted parties. I feel this is an oversight
	// and impose a generous limit of 2k here to account for any future tlv data use.
	if length > 2048 {
		return nil, fmt.Errorf("header lengh of '%d' is greater than the allowed 2048 bytes", length)
	}

	if length > 0 {
		// Read the remainder of the header
		h.RawTLVs = make([]byte, length)
		if _, err := io.ReadFull(r, h.RawTLVs); err != nil {
			return nil, fmt.Errorf("while reading TLVs: %w", err)
		}
	}
	return h, nil
}

func (h *Header) v2EncodeHeader() ([]byte, error) {
	head := make([]byte, 16)
	copy(head, V2Identifier)
	if h.IsLocal {
		head[12] = 0x20
	} else {
		head[12] = 0x21
	}
	var data []byte
	if h.SrcAddr != nil {
		if h.DstAddr == nil {
			return nil, errors.New("cannot write header with nil SrcAddr")
		}
		if h.SrcAddr.Network() != h.DstAddr.Network() {
			return nil, errors.New("cannot write header with a different network")
		}
		var srcIP, dstIP net.IP
		var srcPort, dstPort int
		switch h.SrcAddr.Network() {
		case "tcp":
			head[13] |= 0x01
			srcAddr := h.SrcAddr.(*net.TCPAddr)
			dstAddr := h.DstAddr.(*net.TCPAddr)
			srcIP = srcAddr.IP
			srcPort = srcAddr.Port
			dstIP = dstAddr.IP
			dstPort = dstAddr.Port
		case "udp":
			head[13] |= 0x02
			srcAddr := h.SrcAddr.(*net.UDPAddr)
			dstAddr := h.DstAddr.(*net.UDPAddr)
			srcIP = srcAddr.IP
			srcPort = srcAddr.Port
			dstIP = dstAddr.IP
			dstPort = dstAddr.Port
		}
		if srcIP != nil {
			if srcIP.To4() == nil {
				head[13] |= 0x20
				data = make([]byte, ipv6AddressLen)
				copy(data[0:16], srcIP.To16())
				copy(data[16:32], dstIP.To16())
				binary.BigEndian.PutUint16(data[32:34], uint16(srcPort))
				binary.BigEndian.PutUint16(data[34:36], uint16(dstPort))
			} else {
				head[13] |= 0x10
				data = make([]byte, ipv4AddressLen)
				copy(data[0:4], srcIP.To4())
				copy(data[4:8], dstIP.To4())
				binary.BigEndian.PutUint16(data[8:10], uint16(srcPort))
				binary.BigEndian.PutUint16(data[10:12], uint16(dstPort))
			}
		}
	}
	length := len(data)
	if l := len(h.RawTLVs); l > 0 {
		length += l
	}
	if length > 0 {
		binary.BigEndian.PutUint16(head[14:16], uint16(length))
	}

	return slices.Concat(head, data, h.RawTLVs), nil
}

const tlvHeaderLen = 3

// ParseTLVs parses the Header.RawTLVS byte string into a TLV map
func (h *Header) ParseTLVs() (map[byte][]byte, error) {
	tlv := make(map[byte][]byte)

	var offset int
	for offset+tlvHeaderLen < len(h.RawTLVs) {
		length := int(binary.BigEndian.Uint16(h.RawTLVs[offset+1 : offset+3]))

		// Begin points to the beginning of the value
		begin := offset + tlvHeaderLen
		// End points to the end of the value
		end := begin + length
		if end > len(h.RawTLVs) {
			return nil, fmt.Errorf("TLV '0x%X' length '%d' is larger than trailing header", h.RawTLVs[offset], length)
		}

		tlv[h.RawTLVs[offset]] = h.RawTLVs[begin:end]
		offset = offset + end
	}
	return tlv, nil
}
