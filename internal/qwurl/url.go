// Package qwurl builds and validates QuakeWorld spectate and QTV links.
package qwurl

import (
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

const prefix = "qw://"

// Spectate returns an empty link for an invalid server address.
func Spectate(address string) string {
	return build(address, "spectate")
}

// QTV expects a numeric stream ID followed by @ and a relay address.
func QTV(stream string) string {
	return build(stream, "qtvplay")
}

func build(target, action string) string {
	if !validTarget(target, action) {
		return ""
	}
	return prefix + target + "/" + action
}

func Valid(link string) bool {
	raw, ok := strings.CutPrefix(link, prefix)
	if !ok {
		return false
	}
	target, action, _ := strings.Cut(raw, "/")
	return validTarget(target, action)
}

var (
	streamID = regexp.MustCompile(`^[0-9]+$`)
	hostName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

func validTarget(target, action string) bool {
	switch action {
	case "spectate":
		return validEndpoint(target)
	case "qtvplay":
		id, relay, ok := strings.Cut(target, "@")
		return ok && streamID.MatchString(id) && validEndpoint(relay)
	}
	return false
}

// A handler forwards the address to the client's console. Accept only
// host:port pairs, including bracketed IPv6 addresses without a zone.
func validEndpoint(address string) bool {
	if strings.HasPrefix(address, "[") {
		addr, err := netip.ParseAddrPort(address)
		return err == nil && addr.Port() > 0 &&
			addr.Addr().Is6() && addr.Addr().Zone() == ""
	}

	host, port, ok := strings.Cut(address, ":")
	if !ok || !hostName.MatchString(host) {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}
