package p2p

//peer is interface that represents the remote node 
type Peer interface {

}

//transport is anything that handles the communication between nodes
//in the network
type Transport interface {
	ListenAndAccept()error
}

