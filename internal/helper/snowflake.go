package helper

import (
    "fmt"
    "os"
    "sync"

    "github.com/bwmarrin/snowflake"
)

var node *snowflake.Node
var once sync.Once

// Initialize Snowflake node
func InitSnowflake() error {
    var err error
    once.Do(func() {
        nodeID := int64(1)
        if os.Getenv("SNOWFLAKE_NODE") != "" {
            fmt.Sscan(os.Getenv("SNOWFLAKE_NODE"), &nodeID)
        }
        node, err = snowflake.NewNode(nodeID)
    })
    return err
}

// Generate a new Snowflake ID
func GenerateID() int64 {
    if node == nil {
        panic("Snowflake node is not initialized. Call InitSnowflake() first.")
    }
    return node.Generate().Int64()
}
// Generate a new Snowflake ID as string
func GenerateIDString() string {
	if node == nil {
		panic("Snowflake node is not initialized. Call InitSnowflake() first.")
	}
	return node.Generate().String()
}