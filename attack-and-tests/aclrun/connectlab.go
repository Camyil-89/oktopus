package aclrun

import (
	"fmt"
	"io"
	"net"
	"sync"

	"oktopus/attack-and-tests/poclib"
)

// ACLConnectTLSPort — HTTPS lab для CONNECT allow-probe (без привилегированного :443).
const ACLConnectTLSPort = 9443

const aclConnectTLSAddr = "127.0.0.1:9443"

// Локальные имена (*.localhost → 127.0.0.1 на типичных ОС); совпадают с policy.squid в PoC.
const (
	domainBlocked  = "deny.localhost"
	domainAllow    = "allow.localhost"
	domainAllowAlt = "other.localhost"
	domainSuffix   = "www.allow.localhost"
	domainWildApex = "wild.localhost"
	domainWildSub  = "www.wild.localhost"
	dstTestNet     = "203.0.113.9"
)

// startACLConnectLab поднимает TLS на :9443 и TCP accept на портах acl-port allow-кейсов.
func startACLConnectLab() (func(), error) {
	stopTLS, err := poclib.StartTLSLab(aclConnectTLSAddr, "ACL_OK", "/")
	if err != nil {
		return nil, err
	}
	plainStops := make([]func(), 0, len(aclPortAllowListenAddrs))
	for _, addr := range aclPortAllowListenAddrs {
		stop, err := startPlainTCPAccept(addr)
		if err != nil {
			for _, s := range plainStops {
				s()
			}
			stopTLS()
			return nil, err
		}
		plainStops = append(plainStops, stop)
	}
	return func() {
		for i := len(plainStops) - 1; i >= 0; i-- {
			plainStops[i]()
		}
		stopTLS()
	}, nil
}

var aclPortAllowListenAddrs = []string{
	"127.0.0.1:2222",
	"127.0.0.1:7999",
}

func startPlainTCPAccept(addr string) (func(), error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", addr, err)
	}
	done := make(chan struct{})
	var once sync.Once
	closeDone := func() { once.Do(func() { close(done) }) }
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-done:
					return
				default:
				}
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(io.Discard, c)
			}(conn)
		}
	}()
	return func() {
		closeDone()
		_ = ln.Close()
	}, nil
}