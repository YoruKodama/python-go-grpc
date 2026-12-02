package main

import (
    "context"
    "crypto/tls"
    "crypto/x509"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"
    "time"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials"
    "google.golang.org/grpc/status"
    "python_go_grpc/server/api"
)

func audit(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo,
    next grpc.UnaryHandler) (interface{}, error) {
    start := time.Now()
    res, err := next(ctx, req)
    log.Printf("method=%s code=%s elapsed=%s", info.FullMethod, status.Code(err), time.Since(start))
    return res, err
}

func main() {
    pair, err := tls.LoadX509KeyPair("certs/server.pem", "certs/server-key.pem")
    if err != nil { log.Fatal(err) }
    pem, err := os.ReadFile("certs/ca.pem")
    if err != nil { log.Fatal(err) }
    pool := x509.NewCertPool()
    if !pool.AppendCertsFromPEM(pem) { log.Fatal("invalid CA certificate") }
    creds := credentials.NewTLS(&tls.Config{
        MinVersion: tls.VersionTLS12,
        Certificates: []tls.Certificate{pair}, ClientCAs: pool,
        ClientAuth: tls.RequireAndVerifyClientCert,
    })
    secure := grpc.NewServer(grpc.Creds(creds), grpc.UnaryInterceptor(audit))
    local := grpc.NewServer(grpc.UnaryInterceptor(audit))
    api.RegisterDiceServiceServer(secure, &api.Server{})
    api.RegisterDiceServiceServer(local, &api.Server{})
    servers := []*grpc.Server{secure, local}
    addresses := []string{"127.0.0.1:8443", "127.0.0.1:50051"}
    for i, srv := range servers {
        listener, err := net.Listen("tcp", addresses[i])
        if err != nil { log.Fatal(err) }
        log.Printf("listening on %s", addresses[i])
        go func(s *grpc.Server, l net.Listener) {
            if err := s.Serve(l); err != nil { log.Print(err) }
        }(srv, listener)
    }
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop
    for _, srv := range servers { srv.Stop() }
}
