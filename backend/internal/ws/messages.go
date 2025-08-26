package ws


type Envelope struct {
Type string `json:"type"` // join, leave, draw, clear, sync
Room string `json:"room"`
Data interface{} `json:"data"`
}


// Drawing deltas are Fabric object patches or commands
// Example Data for freehand path:
// { "op": "add", "object": { ...fabricObject } }