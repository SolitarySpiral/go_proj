package main

type Value any

type Param struct {
	Name     string
	Type     TypeRef
	Optional bool
}

type Operation struct {
	Name       string
	ID         uint64
	Params     []Param
	ResultType TypeRef
}

type Schema struct {
	Operations map[string]Operation
	Types      map[string]Type
}

func main() {
	//Call(ctx, operationName string, args map[string]Value) (Value, error)
}
