package shared

import "github.com/monstercameron/GoWebFrameWerks/rpc"

type Greeting struct {
	Message string `json:"message"`
}

var Registry = rpc.NewRegistry()

var Hello = rpc.Query[struct{}, Greeting](Registry, "hello")
