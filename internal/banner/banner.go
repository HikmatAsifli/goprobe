package banner

import (
	"net"
	"time"
)

// Grab - Perform banner grabbing with timeout
func Grab(conn net.Conn, timeout time.Duration) string {
	_ = conn.SetReadDeadline(time.Now().Add(timeout))

	buff := make([]byte, 4096)
	n, err := conn.Read(buff)
	if err != nil {
		return ""
	}

	banner := string(buff[:n])
	if len(banner) > 200 {
		banner = banner[:200] + "..."
	}

	return banner
}

// SendProbe - Send protocol-specific probe
func SendProbe(conn net.Conn, protocol string) error {
	var probe []byte

	switch protocol {
	case "http", "https":
		probe = []byte("HEAD / HTTP/1.0\r\n\r\n")
	case "smtp":
		probe = []byte("EHLO goprobe\r\n")
	case "ftp":
		// FTP servers send banner automatically
		return nil
	case "ssh":
		// SSH servers send banner automatically
		return nil
	default:
		return nil
	}

	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err := conn.Write(probe)
	return err
}
