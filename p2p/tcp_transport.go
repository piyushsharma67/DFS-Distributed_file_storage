package p2p

import (
	"fmt"
	"net"
	"sync"
)


type TcpTransportOptions struct{
	ListenAddr string
	HandshakeFunc HandShakeFunc
	Decode Decode
}

type TCPTransport struct {
	listener      net.Listener
	mu            sync.RWMutex
	peers         map[net.Addr]Peer
	TCPTransportOps TcpTransportOptions
}

// TCPPeer represents the node over the established connection
type TCPPeer struct {
	conn net.Conn
	//if we dial a connection  and retrieve a connection => outbound true
	// if we accept and retrieve a conenction => outbound false
	outbound bool
}


func NewTcpPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		conn:     conn,
		outbound: outbound,
	}
}

func NewTcpTransport(opts TcpTransportOptions ) *TCPTransport {
	return &TCPTransport{
		TCPTransportOps: opts,
	}
}

func (t *TCPTransport) ListenAndAccept() error {
	var err error
	t.listener, err = net.Listen("tcp", t.TCPTransportOps.ListenAddr)

	if err != nil {
		return err
	}

	go t.StartAcceptLoop()

	return nil
}

func (t *TCPTransport) StartAcceptLoop() {
	for {
		conn, err := t.listener.Accept()

		if err != nil {
			fmt.Printf("TCP: accept error %v \n", err)
		}
		fmt.Printf("new incoming connection %v\n", conn)
		go t.handleConn(conn)
	}

}

type Temp struct{}

func (t *TCPTransport) handleConn(conn net.Conn) {
	peer:=NewTcpPeer(conn,false)

	if err:=t.TCPTransportOps.HandshakeFunc(peer);err!=nil{
		conn.Close()
		fmt.Printf("TCP handshake error : %s",err)
		return
	}
	

	msg := &Temp{}
	for {
		if err := t.TCPTransportOps.Decode.Decode(conn, msg); err != nil {
			fmt.Printf("TCP error %s \n", err)
			continue
		}
	}

}
