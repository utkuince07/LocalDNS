//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
)

// Normal mod yalnızca Windows'ta var; bypassLoop başka sistemde çağrılmaz.
func selfPID() uint32 { return uint32(os.Getpid()) }

func listTCP() ([]tcpConn, error) { return nil, errors.New("yalnızca Windows") }

type exeCache struct{}

func newExeCache() *exeCache             { return &exeCache{} }
func (*exeCache) keep([]tcpConn)         {}
func (*exeCache) path(uint32) string     { return "" }
func (*exeCache) name(exe string) string { return filepath.Base(exe) }
