package main

import (
	"log"

	"github.com/piyushsharma67/dfs/p2p"
)

func main() {
	tr := p2p.NewTcpTransport(p2p.TcpTransportOptions{ListenAddr: ":3000"})

	if err := tr.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}
	select {}
}
