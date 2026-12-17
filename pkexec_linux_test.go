//go:build linux && !android && !androidlinux

package main

import (
	"os"
	"os/user"
	"strconv"
	"testing"
)

func TestAdoptPkexecUser(t *testing.T) {
	me, err := user.Current()
	if err != nil {
		t.Skip(err)
	}
	t.Setenv("SUDO_USER", "")
	t.Setenv("SUDO_UID", "")
	t.Setenv("PKEXEC_UID", strconv.Itoa(os.Getuid()))
	adoptPkexecUser()
	if os.Getuid() == 0 {
		if os.Getenv("SUDO_USER") != "" { // root'un kendisi için kullanılmaz
			t.Errorf("root için SUDO_USER verildi: %q", os.Getenv("SUDO_USER"))
		}
		return
	}
	if got := os.Getenv("SUDO_USER"); got != me.Username || os.Getenv("SUDO_UID") != me.Uid {
		t.Errorf("SUDO_USER=%q SUDO_UID=%q, beklenen %q %q", got, os.Getenv("SUDO_UID"), me.Username, me.Uid)
	}
	t.Setenv("SUDO_USER", "baska")
	adoptPkexecUser() // sudo ile açıldıysa dokunulmaz
	if os.Getenv("SUDO_USER") != "baska" {
		t.Error("sudo'nun verdiği kullanıcı değiştirildi")
	}
}
