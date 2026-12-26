package qwurl

import "testing"

func TestSpectate(t *testing.T) {
	for _, address := range []string{
		"arena.example:27500", "192.0.2.1:27500", "[2001:db8::1]:27500",
	} {
		link := Spectate(address)
		if link != "qw://"+address+"/spectate" || !Valid(link) {
			t.Errorf("unexpected spectate link %q", link)
		}
	}

	for _, address := range []string{
		"", "host", "host:0", "host:65536", "host:27500/join",
		"host;command:27500", "host\n:27500", "[fe80::1%eth0]:27500",
		"[::1]:0", "2001:db8::1:27500", "a@b:27500",
	} {
		link := "qw://" + address + "/spectate"
		if Spectate(address) != "" || Valid(link) {
			t.Errorf("accepted server address %q", address)
		}
	}
}

func TestQTV(t *testing.T) {
	const relay = "7@[2001:db8::1]:28000"
	link := QTV(relay)
	if link != "qw://"+relay+"/qtvplay" || !Valid(link) {
		t.Errorf("unexpected QTV link %q", link)
	}

	for _, stream := range []string{
		"relay:28000", "stream@relay:28000", "1@relay:0",
		"1@relay:28000/join", "1@relay;command:28000",
	} {
		link := "qw://" + stream + "/qtvplay"
		if QTV(stream) != "" || Valid(link) {
			t.Errorf("accepted stream %q", stream)
		}
	}
}

func TestUnsupportedLinks(t *testing.T) {
	for _, link := range []string{
		"host:27500/spectate", "https://host:27500/spectate",
		"qw://host:27500/join", "qw://host:27500/spectate/extra",
	} {
		if Valid(link) {
			t.Errorf("accepted %q", link)
		}
	}
}
