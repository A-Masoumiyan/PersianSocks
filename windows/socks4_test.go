package main

import (
    "bytes"
    "context"
    "io"
    "net"
    "testing"
    "time"
)

func TestSocks4HandshakeLocal(t *testing.T) {
    for _, tc := range []struct{ host string; request []byte }{
        {"8.8.8.8", []byte{4,1,1,187,8,8,8,8,0}},
        {"example.org", append([]byte{4,1,1,187,0,0,0,1,0}, []byte("example.org\x00")...)},
    } {
        t.Run(tc.host, func(t *testing.T) {
            listener, err := net.Listen("tcp4", "127.0.0.1:0")
            if err != nil { t.Fatal(err) }
            defer listener.Close()
            result := make(chan error, 1)
            go func() {
                c, err := listener.Accept()
                if err != nil { result <- err; return }
                defer c.Close()
                c.SetDeadline(time.Now().Add(3*time.Second))
                req := make([]byte, len(tc.request))
                if _, err = io.ReadFull(c, req); err != nil { result <- err; return }
                if !bytes.Equal(req, tc.request) { result <- io.ErrUnexpectedEOF; return }
                _, err = c.Write([]byte{0,90,0,0,0,0,0,0})
                result <- err
            }()
            ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
            defer cancel()
            p := listener.Addr().(*net.TCPAddr).Port
            c, err := (Probe{}).tunnel(ctx, Endpoint{Host:"127.0.0.1", Port:p, Type:"SOCKS4"}, tc.host,443)
            if err != nil { t.Fatal(err) }
            c.Close()
            if err := <-result; err != nil { t.Fatal(err) }
        })
    }
}
