package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)


func TestTcpTransport(t *testing.T){
	listenAddress := ":3000"
	tr:= NewTcpTransport(TcpTransportOptions{ListenAddr: ":3000"})

	assert.Equal(t,tr.TCPTransportOps.ListenAddr,listenAddress)

	//Server

	err:=tr.ListenAndAccept()

	assert.Nil(t,err)
}